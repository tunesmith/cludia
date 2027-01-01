// SPDX-FileCopyrightText: 2027 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunesmith/cludia/internal/argfile"
	"github.com/tunesmith/cludia/internal/argument"
)

func ergoFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ergo", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestErgoInterchange(t *testing.T) {
	for _, name := range []string{"legacy", "ergo", "distinct", "loop"} {
		t.Run(name, func(t *testing.T) {
			input := ergoFixture(t, name+".cludia")
			path := filepath.Join(t.TempDir(), name+".cludia")
			writeProcessFixture(t, path, string(input))
			for _, args := range [][]string{{"list", path}, {"component", path, "C1"}, {"root", path, "C1"}} {
				got := singleSourceCommand(t, path, "", args...)
				if want := ergoFixture(t, name+"."+args[0]+".json"); !bytes.Equal(got, want) {
					t.Fatalf("%s contract changed\n%s", args[0], got)
				}
			}
			output := filepath.Join(t.TempDir(), "root.arg")
			singleSourceCommand(t, path, "", "export", path, "--root", "C1", "--output", output)
			assertFileContents(t, path, string(input))
			doc := argfile.Load(output).Document
			want := argfile.Load(path).Document
			if name != "loop" {
				want = argfile.Parse(string(ergoFixture(t, name+".arg"))).Document
			}
			if _, found := doc.MetadataValue(argument.NextIDsMetadataKey); found || !reflect.DeepEqual(doc.Junctors, want.Junctors) || !reflect.DeepEqual(doc.Defeats, want.Defeats) || !reflect.DeepEqual(doc.Statements, want.Statements) {
				t.Fatalf("export changed graph: %+v", doc)
			}
		})
	}
}

func TestErgoMixedExactReferences(t *testing.T) {
	for _, attacked := range []string{"E7", "J7"} {
		path := filepath.Join(t.TempDir(), "distinct.arg")
		input := strings.Replace(string(ergoFixture(t, "distinct.cludia")), "inference J7:", "inference "+attacked+":", 1)
		writeProcessFixture(t, path, input)
		singleSourceCommand(t, path, "challenge_inference_ambiguous", "challenge", path, "C1", "--text", "Which?")
		for _, id := range []string{"E7", "J7"} {
			singleSourceCommand(t, path, "", "show", path, id)
			singleSourceCommand(t, path, "", "component", path, id)
			var ledger ledgerOutput
			data := singleSourceCommand(t, path, "", "ledger", path, "C1", "--inference", id)
			if err := json.Unmarshal(data, &ledger); err != nil || ledger.SelectedInference == nil || ledger.SelectedInference.Junctor.ID != id || ledger.SelectedInference.DisabledByUndercut != (attacked == id) {
				t.Fatal(string(data))
			}
		}
		assertFileContents(t, path, input)
		singleSourceCommand(t, path, "", "add", path, "--text", "Another reading.")
		singleSourceCommand(t, path, "", "add-source", path, "E7", "--source", "P2")
		doc := argfile.Load(path).Document
		if doc.Defeats[0].JunctorID != attacked || doc.Statements[0].Text != "The display says J7." || len(doc.Junctors[0].Sources) != 2 || len(doc.Junctors[1].Sources) != 1 {
			t.Fatal(doc)
		}
	}
}

func TestErgoSparseAllocationAndBatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ergo.cludia")
	input := string(ergoFixture(t, "ergo.cludia"))
	writeProcessFixture(t, path, input)
	derive := []string{"derive", path, "--source", "P1", "--target", "C1", "--allow-single-source", "--junctor-id"}
	singleSourceCommand(t, path, "id_not_next", append(derive, "E49")...)
	singleSourceCommand(t, path, "junctor_id_not_canonical", append(derive, "J50")...)
	assertFileContents(t, path, input)
	singleSourceCommand(t, path, "", append(derive, "E50")...)
	singleSourceCommand(t, path, "", "remove-junctor", path, "E50")
	singleSourceCommand(t, path, "id_not_next", append(derive, "E50")...)
	const batch = `{"schema_version":2,
	"statements":[{"key":"objection","role":"counterpoint","text":"Exception"}],
	"derivations":[{"key":"another","sources":[{"id":"P1"}],"target":{"id":"C1"},"allow_single_source":true}],
	"defeats":[{"from":{"key":"objection"},"scope":"inference","target":{"id":"E42"}}]}`
	bad := writeBatchInput(t, strings.Replace(batch, "E42", "J42", 1))
	singleSourceCommand(t, path, "batch_junctor_id_not_found", "add-batch", path, "--input", bad)
	good := writeBatchInput(t, batch)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	singleSourceCommand(t, path, "", "add-batch", path, "--input", good, "--dry-run")
	assertFileContents(t, path, string(before))
	singleSourceCommand(t, path, "", "add-batch", path, "--input", good)
	doc := argfile.Load(path).Document
	if value, _ := doc.MetadataValue(argument.NextIDsMetadataKey); value != "v1;P=2;L=1;C=2;CP=3;E=52" || doc.Junctors[2].ID != "E51" || doc.Defeats[1].JunctorID != "E42" {
		t.Fatal(doc)
	}
}

func TestErgoReviewedRenumberKeepsDistinctMappings(t *testing.T) {
	for _, prefix := range []string{"E", "J"} {
		path := filepath.Join(t.TempDir(), "mixed.cludia")
		input := strings.Replace(string(ergoFixture(t, "distinct.cludia")), "J=50", prefix+"=50", 1)
		writeProcessFixture(t, path, input)
		var plan renumberOutput
		data := singleSourceCommand(t, path, "", "renumber", path, "--dry-run")
		if err := json.Unmarshal(data, &plan); err != nil || plan.NextIDsBefore.J != 50 || plan.NextIDsAfter.J != 3 || plan.JunctorIDs[0].PreviousID != "E7" || plan.JunctorIDs[0].CurrentID != prefix+"1" || plan.JunctorIDs[1].PreviousID != "J7" || plan.JunctorIDs[1].CurrentID != prefix+"2" {
			t.Fatal(string(data))
		}
		assertFileContents(t, path, input)
		singleSourceCommand(t, path, "", "renumber", path, "--apply-token", plan.PlanToken)
		doc := argfile.Load(path).Document
		if doc.Defeats[0].JunctorID != prefix+"2" || doc.Statements[0].Text != "The display says J7." || argument.NextJunctorID(doc) != prefix+"3" {
			t.Fatal(doc)
		}
	}
}

func TestErgoInvalidWorkspaceCannotBeEdited(t *testing.T) {
	input := string(ergoFixture(t, "ergo.cludia"))
	for _, tc := range []struct{ old, replacement, code string }{
		{"E=50", "E=50;J=50", "next_ids_invalid"},
		{"E7:target C1", "E7:target P1", "defeat_inference_target_mismatch"},
		{"E7:target C1", "J7:target C1", "defeat_junctor_unknown"},
		{"AND#E42", "AND#E7", "junctor_id_duplicate"},
	} {
		path := filepath.Join(t.TempDir(), "bad.cludia")
		writeProcessFixture(t, path, strings.Replace(input, tc.old, tc.replacement, 1))
		singleSourceCommand(t, path, tc.code, "add", path, "--text", "No change.")
	}
}

func TestErgoDeletionReservesMixedHighWaterMark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.cludia")
	input := strings.Replace(string(ergoFixture(t, "distinct.cludia")), "AND#E7", "AND#E60", 1)
	writeProcessFixture(t, path, input)
	data := singleSourceCommand(t, path, "", "validate", path)
	var validation validateOutput
	if err := json.Unmarshal(data, &validation); err != nil {
		t.Fatal(err)
	}
	assertDiagnostic(t, validation.Diagnostics, "next_ids_stale")
	assertFileContents(t, path, input)
	singleSourceCommand(t, path, "", "remove-junctor", path, "E60")
	doc := argfile.Load(path).Document
	if argument.NextJunctorID(doc) != "J61" || doc.Defeats[0].JunctorID != "J7" {
		t.Fatal(doc)
	}
}
