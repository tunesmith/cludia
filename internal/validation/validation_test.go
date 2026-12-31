// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import (
	"path/filepath"
	"testing"

	"github.com/tunesmith/cludia/internal/argfile"
	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/diagnostic"
)

func TestExamplesValidateUnderExpectedProfiles(t *testing.T) {
	workspace := argfile.ParseFile(filepath.Join("..", "..", "examples", "broken-window-workspace.arg"))
	if diagnostic.HasErrors(workspace.Diagnostics) {
		t.Fatalf("workspace parse: %#v", workspace.Diagnostics)
	}
	if result := Validate(workspace.Document, ProfileCludia); !result.OK() {
		t.Fatalf("workspace validation: %#v", result.Diagnostics)
	}
	strictWorkspace := Validate(workspace.Document, ProfileConcludia)
	if strictWorkspace.OK() {
		t.Fatal("disconnected workspace unexpectedly passed Concludia profile")
	}
	assertCode(t, strictWorkspace.Diagnostics, "concludia_statement_isolated")

	conclusion := argfile.ParseFile(filepath.Join("..", "..", "examples", "broken-window-conclusion.arg"))
	if diagnostic.HasErrors(conclusion.Diagnostics) {
		t.Fatalf("conclusion parse: %#v", conclusion.Diagnostics)
	}
	if result := Validate(conclusion.Document, ProfileConcludia); !result.OK() {
		t.Fatalf("Concludia validation: %#v", result.Diagnostics)
	}
}

func TestCurrentConcludiaFixtureValidates(t *testing.T) {
	parsed := argfile.ParseFile(filepath.Join("..", "argfile", "testdata", "concludia-auto-backups.arg"))
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("fixture parse: %#v", parsed.Diagnostics)
	}
	if result := Validate(parsed.Document, ProfileConcludia); !result.OK() {
		t.Fatalf("current Concludia fixture validation: %#v", result.Diagnostics)
	}
}

func TestNextIDMetadataValidation(t *testing.T) {
	doc := &argument.Document{
		ID: "next-ids", Title: "Next IDs",
		Metadata:   []argument.Metadata{{Key: argument.NextIDsMetadataKey, Value: "v1;P=2;L=1;C=1;CP=1;J=1"}},
		Statements: []argument.Statement{statement("P3", argument.RolePremise)},
	}
	result := Validate(doc, ProfileCludia)
	if !result.OK() {
		t.Fatalf("stale allocator metadata should warn rather than fail: %#v", result.Diagnostics)
	}
	assertCode(t, result.Diagnostics, "next_ids_stale")

	doc.Metadata[0].Value = "v2;P=4;L=1;C=1;CP=1;J=1"
	result = Validate(doc, ProfileCludia)
	if result.OK() {
		t.Fatal("unsupported next-id metadata version validated")
	}
	assertCode(t, result.Diagnostics, "next_ids_invalid")
}

func TestImportedSlugIDCollisionWarnsWithoutInvalidatingWorkspace(t *testing.T) {
	doc := &argument.Document{
		ID: "collision", Title: "Collision",
		Statements: []argument.Statement{
			{ID: "P1", Slug: "shared", Role: argument.RolePremise, Kind: argument.KindFact, Truth: argument.TruthTrue, Text: "One"},
			statement("P2", argument.RolePremise),
			statement("L1", argument.RoleLemma),
		},
		Junctors: []argument.Junctor{{ID: "shared", Connector: argument.ConnectorAND, Sources: []string{"P1", "P2"}, Target: "L1"}},
	}
	result := Validate(doc, ProfileCludia)
	if !result.OK() {
		t.Fatalf("compatibility collision should warn rather than fail: %#v", result.Diagnostics)
	}
	assertCode(t, result.Diagnostics, "statement_slug_shadows_id")
}

func TestSourcedAuthoredTruthWarnsWithoutInvalidatingImportedWorkspace(t *testing.T) {
	doc := &argument.Document{
		ID: "truth", Title: "Truth",
		Statements: []argument.Statement{
			statement("P1", argument.RolePremise), statement("P2", argument.RolePremise),
			statement("CP1", argument.RoleCounterpoint),
		},
		Junctors: []argument.Junctor{{ID: "J1", Connector: argument.ConnectorAND, Sources: []string{"P1", "P2"}, Target: "CP1"}},
	}
	result := Validate(doc, ProfileCludia)
	if !result.OK() {
		t.Fatalf("legacy sourced truth should warn: %#v", result.Diagnostics)
	}
	assertCode(t, result.Diagnostics, "nonleaf_authored_truth_ignored")
}

func TestRetainedLoopAndFreshAdmission(t *testing.T) {
	doc := &argument.Document{
		ID: "cycle", Title: "Cycle",
		Statements: []argument.Statement{
			statement("P1", argument.RolePremise),
			statement("P2", argument.RolePremise),
			statement("L1", argument.RoleLemma),
		},
		Junctors: []argument.Junctor{
			{ID: "J1", Connector: argument.ConnectorAND, Sources: []string{"P1", "P2"}, Target: "L1"},
			{ID: "J2", Connector: argument.ConnectorAND, Sources: []string{"L1", "P2"}, Target: "P1"},
		},
	}
	if !Validate(doc, ProfileCludia).OK() {
		t.Fatal("retained loop rejected")
	}
	assertCode(t, ValidateEdit(nil, doc, ProfileCludia).Diagnostics, "relation_cycle")
	doc.Statements[0].Role = argument.RoleLemma
	doc.Statements[0].Truth = argument.TruthUnknown
	doc.Statements[1].Truth = argument.TruthTrue
	for _, id := range []string{"L1", "P1"} {
		doc.Junctors = append(doc.Junctors, argument.Junctor{ID: "G" + id, Connector: argument.ConnectorAND, Sources: []string{"P2"}, Target: id})
	}
	if r := Validate(doc, ProfileConcludia); !r.OK() {
		t.Fatal(r)
	}
}

func TestConcludiaProfileAcceptsSupportedRecursiveCounterpoint(t *testing.T) {
	doc := &argument.Document{
		ID: "supported-counterpoint", Title: "Supported counterpoint",
		Statements: []argument.Statement{
			statement("P1", argument.RolePremise),
			statement("P2", argument.RolePremise),
			statement("P3", argument.RolePremise),
			statement("CP1", argument.RoleCounterpoint),
			statement("CP2", argument.RoleCounterpoint),
		},
		Junctors: []argument.Junctor{{ID: "J1", Connector: argument.ConnectorAND, Sources: []string{"P1", "P2"}, Target: "CP1"}},
		Defeats: []argument.Defeat{
			{From: "CP1", Scope: argument.DefeatPremise, To: "P3"},
			{From: "CP2", Scope: argument.DefeatCounterpoint, To: "CP1"},
		},
	}
	if result := Validate(doc, ProfileCludia); !result.OK() {
		t.Fatalf("workspace rejected supported recursive counterpoint: %#v", result.Diagnostics)
	}
	if strict := Validate(doc, ProfileConcludia); !strict.OK() {
		t.Fatalf("supported counterpoint rejected: %#v", strict.Diagnostics)
	}
	doc.Defeats[1].To = "P1"
	assertCode(t, Validate(doc, ProfileConcludia).Diagnostics, "defeat_counterpoint_target_role")
	doc.Defeats[1].To = "CP1"
	doc.Defeats[0].To = "CP2"
	doc.Defeats[0].Scope = argument.DefeatCounterpoint
	assertCode(t, Validate(doc, ProfileConcludia).Diagnostics, "relation_cycle")
}

func TestOnlyConcludiaDisallowsDirectChallengeToValuePremise(t *testing.T) {
	value := statement("P1", argument.RolePremise)
	value.Kind = argument.KindValue
	doc := &argument.Document{ID: "value", Title: "Value", Statements: []argument.Statement{value, statement("CP1", argument.RoleCounterpoint), statement("C1", argument.RoleConclusion)},
		Junctors: []argument.Junctor{{ID: "J1", Connector: argument.ConnectorAND, Sources: []string{"P1"}, Target: "C1"}},
		Defeats:  []argument.Defeat{{From: "CP1", Scope: argument.DefeatPremise, To: "P1"}}}
	if !Validate(doc, ProfileCludia).OK() {
		t.Fatal("workspace rejected a local challenge")
	}
	assertCode(t, Validate(doc, ProfileConcludia).Diagnostics, "concludia_value_premise_defeat")
	doc.Defeats[0] = argument.Defeat{From: "CP1", Scope: argument.DefeatInference, JunctorID: "J1", AtTarget: "C1"}
	if strict := Validate(doc, ProfileConcludia); !strict.OK() {
		t.Fatalf("valid undercut rejected: %#v", strict.Diagnostics)
	}
}

func TestConcludiaProfileAcceptsORSingleSourceAndDefeats(t *testing.T) {
	input := `argument compatibility "Compatibility"
premise P1:first ::T "First"
premise P2:second ::T "Second"
lemma L1:either "Either"
  <- OR#J1(P1, P2)
conclusion C1:done "Done"
  <- AND(L1)
undermine CP1:challenge ::T "Challenge" -> premise P1
counterpoint CP2:reply ::T "Reply" -> counterpoint CP1
undercut CP3:undercut ::T "Undercut" -> inference J1:target L1
`
	parsed := argfile.Parse(input)
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	if result := Validate(parsed.Document, ProfileConcludia); !result.OK() {
		t.Fatalf("Concludia compatibility fixture rejected: %#v", result.Diagnostics)
	}
}

func statement(id string, role argument.Role) argument.Statement {
	truth := argument.TruthUnknown
	if role == argument.RolePremise || role == argument.RoleCounterpoint {
		truth = argument.TruthTrue
	}
	return argument.Statement{ID: id, Role: role, Kind: argument.KindFact, Truth: truth, Text: id}
}

func assertCode(t *testing.T, diagnostics []diagnostic.Diagnostic, code string) {
	t.Helper()
	for _, item := range diagnostics {
		if item.Code == code {
			return
		}
	}
	t.Fatalf("diagnostic %q not found in %#v", code, diagnostics)
}

func TestExpandedAndMergedLoops(t *testing.T) {
	d := &argument.Document{ID: "proof", Title: "Proof", Statements: []argument.Statement{statement("P", argument.RolePremise), statement("Q", argument.RolePremise)}}
	add := func(id, src, dst string) {
		d.Junctors = append(d.Junctors, argument.Junctor{ID: id, Target: dst, Sources: []string{src}, Connector: argument.ConnectorAND})
	}
	for _, id := range []string{"A", "B", "C", "D"} {
		d.Statements = append(d.Statements, statement(id, argument.RoleLemma))
		add("G"+id, "P", id)
	}
	add("AB", "A", "B")
	add("BA", "B", "A")
	add("CD", "C", "D")
	add("DC", "D", "C")
	if r := ValidateEdit(nil, d, ProfileCludia); !r.OK() {
		t.Fatal(r)
	}
	before := d.Clone()
	d.Junctors = d.Junctors[1:] // B can no longer be withheld to prove A.
	if r := ValidateEdit(before, d, ProfileCludia); !r.OK() {
		t.Fatal(r)
	}
	before = d.Clone()
	add("BC", "B", "C")
	if r := ValidateEdit(before, d, ProfileCludia); !r.OK() {
		t.Fatal(r)
	}
	before = d.Clone()
	// DB is independent but the old AB return path still depends on B.
	add("DB", "D", "B")
	r := ValidateEdit(before, d, ProfileCludia)
	if r.OK() || r.Diagnostics[0].Element != "AB" {
		t.Fatal(r)
	}
	d = before.Clone()
	d.Junctors[3].Sources = append(d.Junctors[3].Sources, "Q")
	if ValidateEdit(before, d, ProfileCludia).OK() {
		t.Fatal("allowed external source expansion")
	}
	d = before.Clone()
	d.Junctors[5].Sources = append(d.Junctors[5].Sources, "Q")
	if r := ValidateEdit(before, d, ProfileCludia); !r.OK() {
		t.Fatal(r)
	}
	before = d.Clone()
	add("restore", "Q", "A")
	if r := ValidateEdit(before, d, ProfileCludia); !r.OK() {
		t.Fatal(r)
	}
	add("DB", "D", "B")
	if r := ValidateEdit(before, d, ProfileCludia); !r.OK() {
		t.Fatal(r)
	}
}

func TestDefeatFeedbackRejected(t *testing.T) {
	d := &argument.Document{ID: "loop", Title: "Loop", Statements: []argument.Statement{statement("P", argument.RolePremise), statement("L", argument.RoleLemma), statement("CP", argument.RoleCounterpoint), statement("R", argument.RoleCounterpoint)},
		Junctors: []argument.Junctor{{ID: "J", Target: "L", Sources: []string{"P"}, Connector: argument.ConnectorAND}, {ID: "K", Target: "CP", Sources: []string{"L"}, Connector: argument.ConnectorAND}},
		Defeats:  []argument.Defeat{{Scope: argument.DefeatInference, From: "CP", JunctorID: "J", AtTarget: "L"}, {Scope: argument.DefeatCounterpoint, From: "R", To: "CP"}}}
	d.Statements[2].Truth = argument.TruthUnknown
	for _, truth := range []argument.Truth{argument.TruthTrue, argument.TruthFalse} {
		d.Statements[0].Truth = truth
		for _, profile := range []Profile{ProfileCludia, ProfileConcludia} {
			assertCode(t, Validate(d, profile).Diagnostics, "relation_cycle")
		}
	}
}
