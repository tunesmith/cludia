// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/diagnostic"
	"github.com/tunesmith/cludia/internal/evaluation"
	"github.com/tunesmith/cludia/internal/topology"
)

type Profile string

const (
	ProfileCludia    Profile = "cludia"
	ProfileConcludia Profile = "concludia"
)

type Result struct {
	Profile     Profile                 `json:"profile"`
	Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
}

func (r Result) OK() bool {
	return !diagnostic.HasErrors(r.Diagnostics)
}

// Validate checks retained Cludia state or eligibility for a new Concludia import.
func Validate(doc *argument.Document, profile Profile) Result {
	if profile == ProfileConcludia {
		return ValidateEdit(nil, doc, profile)
	}
	return ValidateEdit(doc, doc, profile)
}

// ValidateEdit compares complete snapshots. A nil baseline means fresh admission.
// Using the same snapshot for both checks retained state without claiming history.
func ValidateEdit(before, doc *argument.Document, profile Profile) Result {
	result := Result{Profile: profile, Diagnostics: []diagnostic.Diagnostic{}}
	if profile != ProfileCludia && profile != ProfileConcludia {
		result.error("profile_unknown", fmt.Sprintf("unknown validation profile %q", profile), "")
		return result
	}
	if doc == nil {
		result.error("document_nil", "document is nil", "")
		return result
	}
	if strings.TrimSpace(doc.ID) == "" {
		result.error("document_id_required", "document id is required", "")
	}
	if strings.TrimSpace(doc.Title) == "" {
		result.error("document_title_required", "document title is required", doc.ID)
	}
	if len(doc.Statements) == 0 {
		result.error("statements_required", "document must contain at least one statement", doc.ID)
		return result
	}
	_, _, _, present, staleNamespaces, nextIDsErr := argument.InspectNextIDs(doc)
	if nextIDsErr != nil {
		result.error("next_ids_invalid", nextIDsErr.Error(), argument.NextIDsMetadataKey)
	} else if present && len(staleNamespaces) > 0 {
		result.warning(
			"next_ids_stale",
			fmt.Sprintf("%s is behind current canonical IDs in namespaces %s; the next ID-affecting mutation will advance it safely", argument.NextIDsMetadataKey, strings.Join(staleNamespaces, ", ")),
			argument.NextIDsMetadataKey,
		)
	}

	statementByID := make(map[string]argument.Statement, len(doc.Statements))
	slugOwner := make(map[string]string, len(doc.Statements))
	allIDs := make(map[string]string, len(doc.Statements)+len(doc.Junctors))
	incomingSupport := make(map[string]int, len(doc.Statements))
	supportSources := make(map[string]bool, len(doc.Statements))
	undirected := make(map[string]map[string]bool, len(doc.Statements))

	for _, statement := range doc.Statements {
		undirected[statement.ID] = make(map[string]bool)
		if !argument.ValidID(statement.ID) {
			result.error("statement_id_invalid", fmt.Sprintf("invalid statement id %q", statement.ID), statement.ID)
		}
		if owner, exists := allIDs[statement.ID]; exists {
			result.error("id_duplicate", fmt.Sprintf("id %q is already used by %s", statement.ID, owner), statement.ID)
		} else {
			allIDs[statement.ID] = "statement"
		}
		if _, exists := statementByID[statement.ID]; exists {
			result.error("statement_id_duplicate", fmt.Sprintf("duplicate statement id %q", statement.ID), statement.ID)
		} else {
			statementByID[statement.ID] = statement
		}
		if statement.Slug != "" {
			if !argument.ValidSlug(statement.Slug) {
				result.error("statement_slug_invalid", fmt.Sprintf("invalid statement slug %q", statement.Slug), statement.ID)
			}
			if owner, exists := slugOwner[statement.Slug]; exists {
				result.error("statement_slug_duplicate", fmt.Sprintf("slug %q is already used by %s", statement.Slug, owner), statement.ID)
			} else {
				slugOwner[statement.Slug] = statement.ID
			}
		}
		switch statement.Role {
		case argument.RolePremise, argument.RoleLemma, argument.RoleConclusion, argument.RoleCounterpoint:
		default:
			result.error("statement_role_invalid", fmt.Sprintf("invalid role %q", statement.Role), statement.ID)
		}
		switch statement.Kind {
		case argument.KindFact, argument.KindValue:
		default:
			result.error("statement_kind_invalid", fmt.Sprintf("invalid kind %q", statement.Kind), statement.ID)
		}
		switch statement.Truth {
		case argument.TruthTrue, argument.TruthFalse, argument.TruthUnknown:
		default:
			result.error("statement_truth_invalid", fmt.Sprintf("invalid truth %q", statement.Truth), statement.ID)
		}
		if statement.Role != argument.RolePremise && statement.Role != argument.RoleCounterpoint && statement.Truth != argument.TruthUnknown {
			result.error("statement_truth_role_invalid", "only premises and counterpoints may have non-unknown truth", statement.ID)
		}
		if strings.TrimSpace(statement.Text) == "" {
			result.error("statement_text_required", "statement text is required", statement.ID)
		}
	}

	junctorByID := make(map[string]argument.Junctor, len(doc.Junctors))
	for _, junctor := range doc.Junctors {
		if !argument.ValidID(junctor.ID) {
			result.error("junctor_id_invalid", fmt.Sprintf("invalid junctor id %q", junctor.ID), junctor.ID)
		}
		if owner, exists := allIDs[junctor.ID]; exists {
			result.error("id_duplicate", fmt.Sprintf("id %q is already used by %s", junctor.ID, owner), junctor.ID)
		} else {
			allIDs[junctor.ID] = "junctor"
		}
		if _, exists := junctorByID[junctor.ID]; exists {
			result.error("junctor_id_duplicate", fmt.Sprintf("duplicate junctor id %q", junctor.ID), junctor.ID)
		} else {
			junctorByID[junctor.ID] = junctor
		}
		if junctor.Connector != argument.ConnectorAND && junctor.Connector != argument.ConnectorOR {
			result.error("junctor_connector_invalid", fmt.Sprintf("invalid connector %q", junctor.Connector), junctor.ID)
		}
		if len(junctor.Sources) == 0 || (junctor.Connector == argument.ConnectorOR && len(junctor.Sources) < 2) {
			result.error("junctor_sources_too_few", "AND requires at least one source and OR requires at least two", junctor.ID)
		}
		if profile == ProfileConcludia && len(junctor.Sources) > 3 {
			result.warning("concludia_junctor_sources_many", fmt.Sprintf("junctor has %d sources; prefer at most 3 and introduce lemmas for clarity", len(junctor.Sources)), junctor.ID)
		}
		if _, exists := statementByID[junctor.Target]; !exists {
			result.error("junctor_target_unknown", fmt.Sprintf("junctor target %q does not exist", junctor.Target), junctor.ID)
		} else {
			incomingSupport[junctor.Target]++
		}
		seenSources := make(map[string]bool, len(junctor.Sources))
		for _, source := range junctor.Sources {
			if seenSources[source] {
				result.error("junctor_source_duplicate", fmt.Sprintf("source %q appears more than once", source), junctor.ID)
			}
			seenSources[source] = true
			if _, exists := statementByID[source]; !exists {
				result.error("junctor_source_unknown", fmt.Sprintf("junctor source %q does not exist", source), junctor.ID)
				continue
			}
			supportSources[source] = true
			if _, targetExists := statementByID[junctor.Target]; targetExists {
				addUndirected(undirected, source, junctor.Target)
			}
		}
	}

	for _, statement := range doc.Statements {
		slug, ownerID := statement.Slug, statement.ID
		if slug == "" {
			continue
		}
		if exact, exists := statementByID[slug]; exists && exact.ID == ownerID {
			continue
		}
		if ownerType, exists := allIDs[slug]; exists {
			result.warning(
				"statement_slug_shadows_id",
				fmt.Sprintf("slug %q on statement %s is shadowed by a durable %s id; exact IDs take precedence", slug, ownerID, ownerType),
				ownerID,
			)
		}
	}

	for _, statement := range doc.Statements {
		if incomingSupport[statement.ID] > 0 && statement.Truth != argument.TruthUnknown {
			result.warning(
				"nonleaf_authored_truth_ignored",
				fmt.Sprintf("statement %s has incoming support; stored truth %s is ignored during evaluation and should be normalized to U", statement.ID, statement.Truth),
				statement.ID,
			)
		}
	}

	defeatsBySource := make(map[string]bool, len(doc.Defeats))
	for _, defeat := range doc.Defeats {
		source, sourceExists := statementByID[defeat.From]
		if !sourceExists {
			result.error("defeat_source_unknown", fmt.Sprintf("defeat source %q does not exist", defeat.From), defeat.From)
		} else if source.Role != argument.RoleCounterpoint {
			result.error("defeat_source_role", "defeat source must be a counterpoint", defeat.From)
		}
		if defeatsBySource[defeat.From] {
			result.error("defeat_source_multiple", "a counterpoint may have only one defeat target in .arg syntax", defeat.From)
		}
		defeatsBySource[defeat.From] = true

		switch defeat.Scope {
		case argument.DefeatPremise:
			target, exists := statementByID[defeat.To]
			if !exists {
				result.error("defeat_target_unknown", fmt.Sprintf("defeat target %q does not exist", defeat.To), defeat.From)
			} else {
				if target.Role != argument.RolePremise {
					result.error("defeat_premise_target_role", "premise-scope defeat must target a premise", defeat.From)
				}
				if sourceExists {
					validateDefeatEdge(defeat.From, defeat.To, undirected, &result)
				}
				if profile == ProfileConcludia && target.Role == argument.RolePremise && target.Kind == argument.KindValue {
					result.error("concludia_value_premise_defeat", fmt.Sprintf("value premise %q cannot be challenged directly in Concludia", defeat.To), defeat.From)
				}
				if profile == ProfileConcludia && incomingSupport[defeat.To] > 0 {
					result.error("concludia_defeat_target_not_leaf", fmt.Sprintf("defeat target %q must have no incoming support", defeat.To), defeat.From)
				}
			}
		case argument.DefeatCounterpoint:
			target, exists := statementByID[defeat.To]
			if !exists {
				result.error("defeat_target_unknown", fmt.Sprintf("defeat target %q does not exist", defeat.To), defeat.From)
			} else {
				if target.Role != argument.RoleCounterpoint {
					result.error("defeat_counterpoint_target_role", "counterpoint-scope defeat must target a counterpoint", defeat.From)
				}
				if sourceExists {
					validateDefeatEdge(defeat.From, defeat.To, undirected, &result)
				}
			}
		case argument.DefeatInference:
			junctor, exists := junctorByID[defeat.JunctorID]
			if !exists {
				result.error("defeat_junctor_unknown", fmt.Sprintf("defeat junctor %q does not exist", defeat.JunctorID), defeat.From)
			}
			if _, exists := statementByID[defeat.AtTarget]; !exists {
				result.error("defeat_target_unknown", fmt.Sprintf("inference defeat target %q does not exist", defeat.AtTarget), defeat.From)
			} else {
				if defeat.From == defeat.AtTarget {
					result.error("defeat_self", "a counterpoint cannot defeat itself", defeat.From)
				}
				if sourceExists {
					addUndirected(undirected, defeat.From, defeat.AtTarget)
				}
			}
			if exists && junctor.Target != defeat.AtTarget {
				result.error("defeat_inference_target_mismatch", fmt.Sprintf("inference defeat target %q does not match junctor target %q", defeat.AtTarget, junctor.Target), defeat.From)
			}
		default:
			result.error("defeat_scope_invalid", fmt.Sprintf("invalid defeat scope %q", defeat.Scope), defeat.From)
		}
	}

	if id := topology.Feedback(doc); id != "" {
		result.error("relation_cycle", "dependency cycle through defeat from "+id, id)
	} else if result.OK() {
		checkLoops(before, doc, &result)
	}
	if profile == ProfileConcludia {
		validateConcludia(doc, statementByID, incomingSupport, supportSources, undirected, &result)
	}
	return result
}

func validateDefeatEdge(from, to string, undirected map[string]map[string]bool, result *Result) {
	if from == to {
		result.error("defeat_self", "a counterpoint cannot defeat itself", from)
		return
	}
	addUndirected(undirected, from, to)
}

func validateConcludia(doc *argument.Document, statements map[string]argument.Statement, incoming map[string]int, supportSources map[string]bool, undirected map[string]map[string]bool, result *Result) {
	if len(doc.Statements) == 1 {
		result.error("concludia_graph_too_small", "Concludia argument must contain more than one statement", doc.ID)
	}
	conclusionCount := 0
	for _, statement := range doc.Statements {
		if statement.Role == argument.RoleConclusion {
			conclusionCount++
		}
		if statement.Role == argument.RolePremise && incoming[statement.ID] > 0 {
			result.error("concludia_premise_supported", "premise must not be the target of support; promote it to a lemma", statement.ID)
		}
		if statement.Role == argument.RoleLemma && !supportSources[statement.ID] {
			result.warning("concludia_lemma_targetless", "lemma does not support another statement", statement.ID)
		}
		if len(undirected[statement.ID]) == 0 {
			result.error("concludia_statement_isolated", "statement is isolated", statement.ID)
		}
	}
	if conclusionCount == 0 {
		result.warning("concludia_conclusion_missing", "argument has no conclusion; treat it as a draft", doc.ID)
	}

	root := ""
	if declared, ok := doc.MetadataValue("root"); ok {
		if statement, exists := doc.Statement(declared); exists {
			root = statement.ID
		}
	}
	if root == "" {
		for _, statement := range doc.Statements {
			if statement.Role == argument.RoleConclusion {
				root = statement.ID
				break
			}
		}
	}
	if root == "" && len(doc.Statements) > 0 {
		root = doc.Statements[0].ID
	}
	visited := make(map[string]bool, len(statements))
	queue := []string{root}
	visited[root] = true
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for next := range undirected[current] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	for _, statement := range doc.Statements {
		if !visited[statement.ID] {
			result.error("concludia_statement_disconnected", fmt.Sprintf("statement is disconnected from root %q", root), statement.ID)
		}
	}
}

func addUndirected(graph map[string]map[string]bool, left, right string) {
	if graph[left] == nil {
		graph[left] = make(map[string]bool)
	}
	if graph[right] == nil {
		graph[right] = make(map[string]bool)
	}
	graph[left][right] = true
	graph[right][left] = true
}

func (r *Result) error(code, message, element string) {
	r.Diagnostics = append(r.Diagnostics, diagnostic.Diagnostic{Code: code, Message: message, Severity: diagnostic.SeverityError, Element: element})
}

func (r *Result) warning(code, message, element string) {
	r.Diagnostics = append(r.Diagnostics, diagnostic.Diagnostic{Code: code, Message: message, Severity: diagnostic.SeverityWarning, Element: element})
}

// A new internal link can merge components. Check every participating
// inference in the resulting region, including unchanged return paths.
func checkLoops(before, doc *argument.Document, r *Result) {
	loops := topology.Support(doc).Loops()
	if len(loops) == 0 {
		return
	}
	old := map[string]argument.Junctor{}
	if before != nil {
		for _, j := range before.Junctors {
			old[j.ID] = j
		}
	}
	expanded := map[int]bool{}
	for _, j := range doc.Junctors {
		i, ok := loops[j.ID]
		if !ok {
			continue
		}
		prev := old[j.ID]
		if prev.Target != j.Target || prev.Connector != j.Connector {
			expanded[i] = true
			continue
		}
		for _, src := range j.Sources {
			if !slices.Contains(prev.Sources, src) {
				expanded[i] = true
				break
			}
		}
	}
	proof, err := evaluation.Evaluate(doc)
	if err != nil {
		r.error("evaluation_failed", err.Error(), doc.ID)
		return
	}
	for _, j := range doc.Junctors {
		i, ok := loops[j.ID]
		if !ok {
			continue
		}
		use, _ := proof.Junctor(j.ID)
		if use.Status == evaluation.Independent {
			continue
		}
		msg := fmt.Sprintf("%s → %s is %s", j.ID, j.Target, use.Status)
		if len(use.CircularSources) > 0 {
			msg += " via " + strings.Join(use.CircularSources, ", ")
		}
		msg += ". Establish the required sources without " + j.Target + " before creating or expanding this loop or importing it anew."
		if expanded[i] {
			code := "relation_cycle"
			if slices.Contains(j.Sources, j.Target) {
				code = "support_self"
			}
			r.error(code, msg, j.ID)
		} else {
			code := string(use.Status)
			if use.Status == evaluation.Unproven || use.Status == evaluation.Defeated {
				code = "loop_not_independent"
			}
			r.warning(code, msg, j.ID)
		}
	}
	for _, s := range proof.Statements {
		if s.ProofWarning == evaluation.Downstream {
			r.warning(string(s.ProofWarning), s.ID+" depends on an unsupported loop", s.ID)
		}
	}
}
