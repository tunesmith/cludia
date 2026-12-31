// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package query

import (
	"fmt"
	"sort"

	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/evaluation"
	"github.com/tunesmith/cludia/internal/topology"
)

// TopItem is one non-counterpoint statement with no outgoing support.
type TopItem struct {
	Statement      argument.Statement     `json:"statement"`
	ProofWarning   evaluation.Status      `json:"proof_warning,omitempty"`
	Depth          int                    `json:"depth"`
	Challenged     bool                   `json:"challenged"`
	EffectiveTruth argument.Truth         `json:"effective_truth"`
	TruthSource    evaluation.TruthSource `json:"truth_source"`
	Acceptance     evaluation.Acceptance  `json:"acceptance,omitempty"`
}

// LedgerRow is one statement in a stable component-ordered support derivation.
type LedgerRow struct {
	Statement      argument.Statement     `json:"statement"`
	ProofWarning   evaluation.Status      `json:"proof_warning,omitempty"`
	Depth          int                    `json:"depth"`
	Challenged     bool                   `json:"challenged"`
	Derivations    []Support              `json:"derivations"`
	EffectiveTruth argument.Truth         `json:"effective_truth"`
	TruthSource    evaluation.TruthSource `json:"truth_source"`
	Acceptance     evaluation.Acceptance  `json:"acceptance,omitempty"`
}

// LedgerInference describes one explicitly selected incoming junctor and how
// it relates to the root's complete grounded truth.
type LedgerInference struct {
	Status                     evaluation.Status `json:"status"`
	CircularSources            []string          `json:"circular_sources,omitempty"`
	Junctor                    argument.Junctor  `json:"junctor"`
	EffectiveTruth             argument.Truth    `json:"effective_truth"`
	DisabledByUndercut         bool              `json:"disabled_by_undercut"`
	OtherJustificationsOmitted bool              `json:"other_justifications_omitted"`
	OtherRoutesAffectTruth     bool              `json:"other_routes_affect_truth"`
}

type LedgerInferenceError struct {
	Code    string
	Message string
	Element string
}

func (e *LedgerInferenceError) Error() string { return e.Message }

// Top returns non-counterpoint support sinks in document order.
func Top(doc *argument.Document) []TopItem {
	items := topItems(doc)
	evaluated, err := evaluation.Evaluate(doc)
	if err == nil {
		applyTopEvaluation(items, evaluated)
	}
	return items
}

func topItems(doc *argument.Document) []TopItem {
	if doc == nil {
		return []TopItem{}
	}
	hasOutgoingSupport := make(map[string]bool, len(doc.Statements))
	for _, junctor := range doc.Junctors {
		for _, source := range junctor.Sources {
			hasOutgoingSupport[source] = true
		}
	}
	depths := supportLayout(doc, "", "").depth
	items := make([]TopItem, 0)
	for _, statement := range doc.Statements {
		if statement.Role == argument.RoleCounterpoint || hasOutgoingSupport[statement.ID] {
			continue
		}
		items = append(items, TopItem{
			Statement: statement, Depth: depths[statement.ID],
		})
	}
	return items
}

func TopEvaluated(doc *argument.Document, evaluated evaluation.Result) []TopItem {
	items := topItems(doc)
	applyTopEvaluation(items, evaluated)
	return items
}

func applyTopEvaluation(items []TopItem, evaluated evaluation.Result) {
	for index := range items {
		value, _ := evaluated.Statement(items[index].Statement.ID)
		items[index].ProofWarning = value.ProofWarning
		items[index].Challenged = evaluated.TruthChangedByDefeat(items[index].Statement.ID)
		items[index].EffectiveTruth = value.EffectiveTruth
		items[index].TruthSource = value.TruthSource
		items[index].Acceptance = value.Acceptance
	}
}

// Ledger returns the support-only upstream closure of a selected statement in
// stable, proof-local component order. Defeats contribute challenge state but
// not rows.
func Ledger(doc *argument.Document, reference string) (string, []LedgerRow, error) {
	root, rows, err := ledgerRows(doc, reference, "")
	if err != nil {
		return "", nil, err
	}
	evaluated, err := evaluation.Evaluate(doc)
	if err != nil {
		return "", nil, err
	}
	applyLedgerEvaluation(rows, evaluated)
	return root, rows, nil
}

func ledgerRows(doc *argument.Document, reference, selectedJunctorID string) (string, []LedgerRow, error) {
	if doc == nil {
		return "", nil, fmt.Errorf("document is nil")
	}
	root, ok := doc.Statement(reference)
	if !ok {
		return "", nil, fmt.Errorf("ledger root statement %q not found", reference)
	}
	if root.Role == argument.RoleCounterpoint {
		return "", nil, fmt.Errorf("ledger root statement %s is a counterpoint", root.ID)
	}
	if selectedJunctorID != "" {
		junctor, ok := doc.Junctor(selectedJunctorID)
		if !ok {
			return "", nil, &LedgerInferenceError{
				Code: "ledger_inference_not_found", Message: fmt.Sprintf("selected inference %q was not found", selectedJunctorID), Element: selectedJunctorID,
			}
		}
		if junctor.Target != root.ID {
			return "", nil, &LedgerInferenceError{
				Code:    "ledger_inference_target_mismatch",
				Message: fmt.Sprintf("selected inference %s targets %s rather than ledger root %s", junctor.ID, junctor.Target, root.ID),
				Element: junctor.ID,
			}
		}
	}

	// Order the condensation DAG, keeping cyclic blocks in document order
	// and the requested result last. Preserve every link inside each block.
	layout := supportLayout(doc, root.ID, selectedJunctorID)
	depths := layout.depth
	index := map[string]int{}
	statements := map[string]argument.Statement{}
	for i, st := range doc.Statements {
		index[st.ID] = i
		statements[st.ID] = st
	}
	dependencies := map[string]map[string]bool{}
	outdegree := map[string]int{}
	queue := []string{layout.block[root.ID]}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		dependencies[id] = map[string]bool{}
		for _, member := range layout.members[id] {
			for _, j := range layout.incoming[member] {
				for _, src := range j.Sources {
					source := layout.block[src]
					if source == id || dependencies[id][source] {
						continue
					}
					if outdegree[source] == 0 {
						queue = append(queue, source)
					}
					dependencies[id][source] = true
					outdegree[source]++
				}
			}
		}
	}
	ready := []string{queue[0]}
	reverseOrdered := make([]string, 0, len(queue))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		members := layout.members[id]
		for i := len(members) - 1; i >= 0; i-- {
			reverseOrdered = append(reverseOrdered, members[i])
		}
		for source := range dependencies[id] {
			outdegree[source]--
			if outdegree[source] == 0 {
				ready = append(ready, source)
				sortIDsForReverseLedger(ready, index, depths)
			}
		}
	}
	rows := make([]LedgerRow, 0, len(reverseOrdered))
	for i := len(reverseOrdered) - 1; i >= 0; i-- {
		id := reverseOrdered[i]
		rows = append(rows, LedgerRow{Statement: statements[id], Depth: depths[id], Derivations: layout.incoming[id]})
	}
	return root.ID, rows, nil
}

func LedgerEvaluated(doc *argument.Document, reference string, evaluated evaluation.Result) (string, []LedgerRow, error) {
	root, rows, err := ledgerRows(doc, reference, "")
	if err != nil {
		return "", nil, err
	}
	applyLedgerEvaluation(rows, evaluated)
	return root, rows, nil
}

// LedgerInferenceEvaluated returns the complete upstream closure of one
// explicitly selected junctor at the ledger root. Deeper statements retain all
// of their authored justifications.
func LedgerInferenceEvaluated(doc *argument.Document, reference, junctorID string, evaluated evaluation.Result) (string, []LedgerRow, LedgerInference, error) {
	root, rows, err := ledgerRows(doc, reference, junctorID)
	if err != nil {
		return "", nil, LedgerInference{}, err
	}
	applyLedgerEvaluation(rows, evaluated)
	junctor, _ := doc.Junctor(junctorID)
	junctorValue, _ := evaluated.Junctor(junctor.ID)
	undercut := false
	for _, edge := range evaluated.DisabledInferenceEdges {
		if edge.JunctorID == junctor.ID && edge.AtTarget == root {
			undercut = true
			break
		}
	}
	omitted := false
	for _, candidate := range doc.Junctors {
		if candidate.Target == root && candidate.ID != junctor.ID {
			omitted = true
			break
		}
	}
	selectedOnlyTruth := junctorValue.EffectiveTruth
	if undercut {
		selectedOnlyTruth = argument.TruthFalse
	}
	rootValue, _ := evaluated.Statement(root)
	selection := LedgerInference{
		Status: junctorValue.Status, CircularSources: junctorValue.CircularSources, Junctor: *junctor, EffectiveTruth: junctorValue.EffectiveTruth,
		DisabledByUndercut: undercut, OtherJustificationsOmitted: omitted,
		OtherRoutesAffectTruth: omitted && (selectedOnlyTruth != rootValue.EffectiveTruth || junctorValue.Status == evaluation.Circular),
	}
	selection.Junctor.Sources = append([]string(nil), junctor.Sources...)
	return root, rows, selection, nil
}

func applyLedgerEvaluation(rows []LedgerRow, evaluated evaluation.Result) {
	for index := range rows {
		value, _ := evaluated.Statement(rows[index].Statement.ID)
		rows[index].ProofWarning = value.ProofWarning
		Annotate(rows[index].Derivations, evaluated)
		rows[index].Challenged = evaluated.TruthChangedByDefeat(rows[index].Statement.ID)
		rows[index].EffectiveTruth = value.EffectiveTruth
		rows[index].TruthSource = value.TruthSource
		rows[index].Acceptance = value.Acceptance
	}
}

// StatementDirectlyChallenged reports structural defeat attached to a
// statement or one of its incoming junctors. It intentionally does not apply
// grounded acceptance and is for local inspection rather than the compact !
// marker shown by evaluated overview surfaces.
func StatementDirectlyChallenged(doc *argument.Document, id string) bool {
	if doc == nil {
		return false
	}
	incomingJunctors := make(map[string]bool)
	for _, junctor := range doc.Junctors {
		if junctor.Target == id {
			incomingJunctors[junctor.ID] = true
		}
	}
	for _, defeat := range doc.Defeats {
		if defeat.To == id || defeat.AtTarget == id || (defeat.Scope == argument.DefeatInference && incomingJunctors[defeat.JunctorID]) {
			return true
		}
	}
	return false
}

type layout struct {
	block    map[string]string
	members  map[string][]string
	depth    map[string]int
	incoming map[string][]Support
}

func supportLayout(doc *argument.Document, root, selected string) layout {
	g := topology.Graph{}
	l := layout{map[string]string{}, map[string][]string{}, map[string]int{}, map[string][]Support{}}
	for _, st := range doc.Statements {
		g[st.ID] = nil
		l.incoming[st.ID] = []Support{}
	}
	for _, j := range doc.Junctors {
		if selected != "" && j.Target == root && j.ID != selected {
			continue
		}
		l.incoming[j.Target] = append(l.incoming[j.Target], junctorSupport(j))
		for _, src := range j.Sources {
			g.Add(src, j.Target)
		}
	}
	p := g.Components()
	first := map[int]string{}
	for _, st := range doc.Statements {
		id := st.ID
		i := p.Index[id]
		if first[i] == "" {
			first[i] = id
		}
		key := first[i]
		l.block[id] = key
		if id != root {
			l.members[key] = append(l.members[key], id)
		}
	}
	if root != "" {
		key := l.block[root]
		l.members[key] = append(l.members[key], root)
	}
	depths := make([]int, len(p.Groups))
	for i, group := range p.Groups {
		for _, id := range group {
			l.depth[id] = depths[i]
			for _, v := range g[id] {
				if k := p.Index[v]; k != i {
					depths[k] = max(depths[k], depths[i]+1)
				}
			}
		}
	}
	return l
}

func sortIDsForReverseLedger(ids []string, index, depths map[string]int) {
	sort.SliceStable(ids, func(i, j int) bool {
		if depths[ids[i]] != depths[ids[j]] {
			return depths[ids[i]] < depths[ids[j]]
		}
		return index[ids[i]] > index[ids[j]]
	})
}
