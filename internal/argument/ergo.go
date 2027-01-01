// SPDX-FileCopyrightText: 2027 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package argument

import (
	"fmt"
	"maps"
	"slices"
)

type ErgoResult struct {
	Renames       map[string]string // complete correspondence after conversion
	Proposed      map[string]string // only new renames
	Before, After NextIDs
	Changed       bool
}

// ConvertErgo operates on already resolved IDs. In particular, never run
// positional resolution again when moving an objection to its new label.
func ConvertErgo(doc *Document) (*Document, ErgoResult, error) {
	if doc == nil {
		return nil, ErgoResult{}, mutationError("document_nil", "document is nil", "")
	}
	_, _, before, _, stale, err := InspectNextIDs(doc)
	if err != nil {
		return nil, ErgoResult{}, err
	}
	occupied := make(map[string]string)
	for _, s := range doc.Statements {
		occupied[s.Slug] = "slug of " + s.ID
		occupied[s.ID] = "statement " + s.ID
	}
	for _, j := range doc.Junctors {
		occupied[j.ID] = "inference " + j.ID
	}
	renames := make(map[string]string)
	var conflicts MutationErrors
	for _, j := range doc.Junctors {
		if !isNumberedJ(j.ID) {
			continue
		}
		to := "E" + j.ID[1:]
		if owner, ok := occupied[to]; ok {
			conflicts.Failures = append(conflicts.Failures, MutationError{Code: "ergo_id_collision", Element: j.ID, Message: fmt.Sprintf("cannot convert inference %s to %s: occupied by %s", j.ID, to, owner)})
			continue
		}
		renames[j.ID] = to
	}
	if len(conflicts.Failures) > 0 {
		return nil, ErgoResult{}, &conflicts
	}
	next := doc.Clone()
	for i, j := range next.Junctors {
		next.Junctors[i].ID = mappedReference(renames, j.ID)
	}
	for i, d := range next.Defeats {
		if d.Scope == DefeatInference {
			next.Defeats[i].JunctorID = mappedReference(renames, d.JunctorID)
		}
	}
	after := before
	after.ergo = true
	after.history = make(map[string]string, len(before.history)+len(renames))
	maps.Copy(after.history, before.history)
	maps.Copy(after.history, renames)
	changed := len(renames) > 0 || !before.ergo || len(stale) > 0
	if changed {
		SetNextIDs(next, after)
	}
	return next, ErgoResult{Renames: maps.Clone(after.history), Proposed: renames, Before: before, After: after, Changed: changed}, nil
}

func isNumberedJ(id string) bool {
	return len(id) > 1 && id[0] == 'J' && canonicalNumericIDPattern.MatchString(id)
}

// Check against explicit live identities, including before anonymous singles
// receive generated IDs. A former J identity cannot also be in use.
func validateErgoHistory(doc *Document, history map[string]string) error {
	live := make(map[string]bool, len(doc.Junctors))
	for _, j := range doc.Junctors {
		live[j.ID] = true
	}
	for _, s := range doc.Statements {
		if history[s.ID] != "" || history[s.Slug] != "" {
			return fmt.Errorf("statement %s conflicts with a converted J identity", s.ID)
		}
	}
	for _, from := range slices.Sorted(maps.Keys(history)) {
		to := history[from]
		if live[from] || !live[to] {
			return fmt.Errorf("inference rename %s to %s requires a retired source and a live inference destination", from, to)
		}
	}
	return nil
}

// Capture the counter before deletion and discard only the removed identities.
func (a *IDAllocator) persistRemoval(doc *Document, removed map[string]bool) {
	for from, to := range a.next.history {
		if removed[to] {
			delete(a.next.history, from)
		}
	}
	a.Persist(doc)
}
