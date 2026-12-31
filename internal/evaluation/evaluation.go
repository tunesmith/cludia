// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package evaluation

import (
	"fmt"
	"sort"

	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/topology"
)

const SchemaVersion = 2

type Mode string

const ModeGrounded Mode = "grounded"

type TruthSource string

const (
	TruthAsserted   TruthSource = "asserted"
	TruthDerived    TruthSource = "derived"
	TruthUnassigned TruthSource = "unassigned"
)

type Acceptance string

const (
	AcceptanceIn        Acceptance = "in"
	AcceptanceOut       Acceptance = "out"
	AcceptanceUndecided Acceptance = "undecided"
)

type StatementResult struct {
	ProofWarning   Status         `json:"proof_warning,omitempty"`
	ID             string         `json:"id"`
	StoredTruth    argument.Truth `json:"stored_truth"`
	EffectiveTruth argument.Truth `json:"effective_truth"`
	TruthSource    TruthSource    `json:"truth_source"`
	Acceptance     Acceptance     `json:"acceptance,omitempty"`
}

type JunctorResult struct {
	Target          string         `json:"target"`
	Status          Status         `json:"status"`
	CircularSources []string       `json:"circular_sources,omitempty"`
	ID              string         `json:"id"`
	EffectiveTruth  argument.Truth `json:"effective_truth"`
}

type InferenceEdge struct {
	JunctorID string `json:"junctor_id"`
	AtTarget  string `json:"at_target"`
}

type Result struct {
	SchemaVersion            int               `json:"schema_version"`
	Mode                     Mode              `json:"mode"`
	Statements               []StatementResult `json:"statements"`
	Junctors                 []JunctorResult   `json:"junctors"`
	AcceptedPremiseDefeats   []argument.Defeat `json:"accepted_premise_defeats"`
	AcceptedInferenceDefeats []argument.Defeat `json:"accepted_inference_defeats"`
	DisabledInferenceEdges   []InferenceEdge   `json:"disabled_inference_edges"`
	statementByID            map[string]StatementResult
	junctorByID              map[string]JunctorResult
	baseStatementTruthByID   map[string]argument.Truth
}

func (r Result) Statement(id string) (StatementResult, bool) {
	value, ok := r.statementByID[id]
	return value, ok
}

func (r Result) Junctor(id string) (JunctorResult, bool) {
	value, ok := r.junctorByID[id]
	return value, ok
}

// TruthChangedByDefeat reports whether the grounded defeat overlay changes a
// statement's truth from its support-propagated value. Because both values are
// propagated through the complete support graph, this includes material
// counterpoint effects anywhere upstream, not just defeats attached directly
// to the statement.
func (r Result) TruthChangedByDefeat(id string) bool {
	base, baseOK := r.baseStatementTruthByID[id]
	effective, effectiveOK := r.statementByID[id]
	return baseOK && effectiveOK && base != effective.EffectiveTruth
}

type Error struct {
	Code    string
	Message string
	Element string
}

func (e *Error) Error() string { return e.Message }

func Evaluate(doc *argument.Document) (Result, error) {
	if err := validateReferences(doc); err != nil {
		return Result{}, err
	}
	if id := topology.Feedback(doc); id != "" {
		return Result{}, &Error{Code: "relation_cycle", Message: "dependency cycle through defeat from " + id, Element: id}
	}
	baseStatements := build(doc, nil, nil).solve(false, nil, "", solution{}).truth
	acceptance := groundedAcceptance(doc, baseStatements)
	undermined := make(map[string]bool)
	disabled := make(map[InferenceEdge]bool)
	acceptedPremise := make([]argument.Defeat, 0)
	acceptedInference := make([]argument.Defeat, 0)
	for _, defeat := range doc.Defeats {
		if acceptance[defeat.From] != AcceptanceIn {
			continue
		}
		switch defeat.Scope {
		case argument.DefeatPremise:
			undermined[defeat.To] = true
			acceptedPremise = append(acceptedPremise, defeat)
		case argument.DefeatInference:
			edge := InferenceEdge{JunctorID: defeat.JunctorID, AtTarget: defeat.AtTarget}
			disabled[edge] = true
			acceptedInference = append(acceptedInference, defeat)
		}
	}
	live := build(doc, undermined, disabled)
	actual := live.solve(false, nil, "", solution{})
	warnings, uses := live.diagnose(doc, actual, undermined, disabled)
	result := Result{
		SchemaVersion: SchemaVersion, Mode: ModeGrounded,
		Statements: []StatementResult{}, Junctors: []JunctorResult{},
		AcceptedPremiseDefeats: acceptedPremise, AcceptedInferenceDefeats: acceptedInference,
		DisabledInferenceEdges: []InferenceEdge{},
		statementByID:          make(map[string]StatementResult, len(doc.Statements)),
		junctorByID:            make(map[string]JunctorResult, len(doc.Junctors)),
		baseStatementTruthByID: baseStatements,
	}
	for edge := range disabled {
		result.DisabledInferenceEdges = append(result.DisabledInferenceEdges, edge)
	}
	sort.Slice(result.DisabledInferenceEdges, func(i, j int) bool {
		if result.DisabledInferenceEdges[i].JunctorID != result.DisabledInferenceEdges[j].JunctorID {
			return result.DisabledInferenceEdges[i].JunctorID < result.DisabledInferenceEdges[j].JunctorID
		}
		return result.DisabledInferenceEdges[i].AtTarget < result.DisabledInferenceEdges[j].AtTarget
	})
	incoming := incomingSupport(doc)
	for _, statement := range doc.Statements {
		source := TruthDerived
		if incoming[statement.ID] == 0 {
			if statement.Role == argument.RolePremise || statement.Role == argument.RoleCounterpoint {
				source = TruthAsserted
			} else {
				source = TruthUnassigned
			}
		}
		value := StatementResult{
			ID: statement.ID, StoredTruth: statement.Truth,
			EffectiveTruth: actual.truth[statement.ID], ProofWarning: warnings[statement.ID], TruthSource: source,
		}
		if statement.Role == argument.RoleCounterpoint {
			value.Acceptance = acceptance[statement.ID]
		}
		result.Statements = append(result.Statements, value)
		result.statementByID[value.ID] = value
	}
	for _, junctor := range doc.Junctors {
		value := uses[junctor.ID]
		result.Junctors = append(result.Junctors, value)
		result.junctorByID[value.ID] = value
	}
	return result, nil
}

func And(values []argument.Truth) argument.Truth {
	for _, value := range values {
		if value == argument.TruthFalse {
			return argument.TruthFalse
		}
	}
	for _, value := range values {
		if value == argument.TruthUnknown {
			return argument.TruthUnknown
		}
	}
	return argument.TruthTrue
}

func Or(values []argument.Truth) argument.Truth {
	for _, value := range values {
		if value == argument.TruthTrue {
			return argument.TruthTrue
		}
	}
	for _, value := range values {
		if value == argument.TruthUnknown {
			return argument.TruthUnknown
		}
	}
	return argument.TruthFalse
}

func groundedAcceptance(doc *argument.Document, baseTruths map[string]argument.Truth) map[string]Acceptance {
	active := make(map[string]bool)
	labels := make(map[string]Acceptance)
	// Feedback has been rejected. Process active replies once, from
	// unattacked counterpoints toward their targets.
	pending := map[string]int{}
	targets := map[string][]string{}
	for _, s := range doc.Statements {
		if s.Role != argument.RoleCounterpoint {
			continue
		}
		active[s.ID] = baseTruths[s.ID] == argument.TruthTrue
		labels[s.ID] = AcceptanceOut
		if active[s.ID] {
			labels[s.ID] = AcceptanceIn
		}
	}
	for _, d := range doc.Defeats {
		target := d.To
		// An attack on the proof of an objection also rebuts that objection.
		if d.Scope == argument.DefeatInference {
			target = d.AtTarget
		}
		if active[d.From] && active[target] {
			targets[d.From] = append(targets[d.From], target)
			pending[target]++
		}
	}
	var ready []string
	for id, on := range active {
		if on && pending[id] == 0 {
			ready = append(ready, id)
		}
	}
	for i := 0; i < len(ready); i++ {
		id := ready[i]
		for _, target := range targets[id] {
			if labels[id] == AcceptanceIn {
				labels[target] = AcceptanceOut
			}
			pending[target]--
			if pending[target] == 0 {
				ready = append(ready, target)
			}
		}
	}
	return labels
}

func incomingSupport(doc *argument.Document) map[string]int {
	result := make(map[string]int, len(doc.Statements))
	for _, junctor := range doc.Junctors {
		result[junctor.Target]++
	}
	return result
}

func validateReferences(doc *argument.Document) error {
	if doc == nil {
		return &Error{Code: "evaluation_document_nil", Message: "document is nil"}
	}
	statements := make(map[string]argument.Statement, len(doc.Statements))
	for _, statement := range doc.Statements {
		if _, exists := statements[statement.ID]; exists {
			return &Error{Code: "evaluation_statement_duplicate", Message: fmt.Sprintf("duplicate statement id %q", statement.ID), Element: statement.ID}
		}
		statements[statement.ID] = statement
	}
	junctors := make(map[string]argument.Junctor, len(doc.Junctors))
	for _, junctor := range doc.Junctors {
		_, collision := statements[junctor.ID]
		if _, exists := junctors[junctor.ID]; exists || collision {
			return &Error{Code: "evaluation_junctor_duplicate", Message: fmt.Sprintf("duplicate junctor id %q", junctor.ID), Element: junctor.ID}
		}
		if _, exists := statements[junctor.Target]; !exists {
			return &Error{Code: "evaluation_target_unknown", Message: fmt.Sprintf("junctor target %q does not exist", junctor.Target), Element: junctor.ID}
		}
		for _, source := range junctor.Sources {
			if _, exists := statements[source]; !exists {
				return &Error{Code: "evaluation_source_unknown", Message: fmt.Sprintf("junctor source %q does not exist", source), Element: junctor.ID}
			}
		}
		junctors[junctor.ID] = junctor
	}
	return nil
}
