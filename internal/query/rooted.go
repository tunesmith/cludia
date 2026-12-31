// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package query

import (
	"fmt"

	"github.com/tunesmith/cludia/internal/argument"
)

// Rooted returns the complete upstream support closure and attached recursive
// defeat chains for a selected non-counterpoint statement. The returned
// document is role-reconciled and omits workspace profile metadata so it can be
// validated and serialized as a Concludia artifact.
func Rooted(doc *argument.Document, reference string) (*argument.Document, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is nil")
	}
	root, ok := doc.Statement(reference)
	if !ok {
		return nil, fmt.Errorf("root statement %q not found", reference)
	}
	if root.Role == argument.RoleCounterpoint {
		return nil, fmt.Errorf("root statement %s is a counterpoint", root.ID)
	}
	includedStatements := map[string]bool{root.ID: true}
	includedJunctors := make(map[string]bool)
	includedDefeats := make(map[int]bool)
	// Queue each statement once, including the support of each objection.
	incoming := map[string][]argument.Junctor{}
	attacks := map[string][]int{}
	for _, j := range doc.Junctors {
		incoming[j.Target] = append(incoming[j.Target], j)
	}
	for i, d := range doc.Defeats {
		target := d.To
		if d.Scope == argument.DefeatInference {
			target = d.AtTarget
		}
		attacks[target] = append(attacks[target], i)
	}
	queue := []string{root.ID}
	include := func(id string) {
		if !includedStatements[id] {
			includedStatements[id] = true
			queue = append(queue, id)
		}
	}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		for _, j := range incoming[id] {
			includedJunctors[j.ID] = true
			for _, src := range j.Sources {
				include(src)
			}
		}
		for _, k := range attacks[id] {
			includedDefeats[k] = true
			include(doc.Defeats[k].From)
		}
	}

	result := &argument.Document{
		ID: doc.ID, Title: doc.Title,
		Metadata: []argument.Metadata{}, Statements: []argument.Statement{},
		Junctors: []argument.Junctor{},
		Defeats:  []argument.Defeat{},
	}
	for _, metadata := range doc.Metadata {
		if metadata.Key != "profile" && metadata.Key != "root" && metadata.Key != argument.NextIDsMetadataKey {
			result.Metadata = append(result.Metadata, metadata)
		}
	}
	rootValue := root.ID
	if root.Slug != "" {
		rootValue = root.Slug
	}
	result.Metadata = append(result.Metadata, argument.Metadata{Key: "root", Value: rootValue})
	for _, statement := range doc.Statements {
		if includedStatements[statement.ID] {
			result.Statements = append(result.Statements, statement)
		}
	}
	for _, junctor := range doc.Junctors {
		if includedJunctors[junctor.ID] {
			result.Junctors = append(result.Junctors, copyRootedJunctor(junctor))
		}
	}
	for i, defeat := range doc.Defeats {
		if includedDefeats[i] {
			result.Defeats = append(result.Defeats, defeat)
		}
	}
	reconcileRootedRoles(result, root.ID)
	return result, nil
}

func reconcileRootedRoles(doc *argument.Document, rootID string) {
	incoming := make(map[string]bool)
	for _, junctor := range doc.Junctors {
		incoming[junctor.Target] = true
	}
	for i := range doc.Statements {
		statement := &doc.Statements[i]
		if statement.Role == argument.RoleCounterpoint {
			continue
		}
		switch {
		case statement.ID == rootID:
			statement.Role = argument.RoleConclusion
			statement.Truth = argument.TruthUnknown
		case incoming[statement.ID]:
			statement.Role = argument.RoleLemma
			statement.Truth = argument.TruthUnknown
		default:
			statement.Role = argument.RolePremise
		}
	}
}

func copyRootedJunctor(junctor argument.Junctor) argument.Junctor {
	junctor.Sources = append([]string(nil), junctor.Sources...)
	return junctor
}
