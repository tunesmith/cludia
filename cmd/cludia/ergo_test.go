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

func ergoCommand(t *testing.T, path string, args ...string) ergoOutput {
	t.Helper()
	data := singleSourceCommand(t, path, "", append([]string{"convert-ergo", path}, args...)...)
	var out ergoOutput
	if err := json.Unmarshal(data, &out); err != nil || out.SchemaVersion != 2 || out.PlanToken == "" || out.Renames == nil || out.Changes == nil || out.Diagnostics == nil {
		t.Fatal(string(data), err)
	}
	return out
}

func TestConvertErgoHistoricalNumbering(t *testing.T) {
	const input = `argument old "J1"
meta profile="cludia", custom="J2", root="finding"
premise P1 ::T "J1 is in the report."
premise P2 ::F "Second"
conclusion C1:finding "Result"
  <- AND(P1); AND(P1,P2); OR#E60(P2,P1); AND#J07(P1,P2)
undercut CP1 ::T "Exception" -> inference J1:target C1
counterpoint CP2 ::U "Check" -> counterpoint CP1
`
	for _, counter := range []string{"", ", cludia-next-ids=\"v1;P=1;L=1;C=1;CP=1;J=2\""} {
		path := filepath.Join(t.TempDir(), "case.arg")
		source := strings.Replace(input, `root="finding"`, `root="finding"`+counter, 1)
		writeProcessFixture(t, path, source)
		before := argfile.Load(path).Document
		if argument.NextJunctorID(before) != "J61" {
			t.Fatal(before)
		}
		preview := ergoCommand(t, path, "--dry-run")
		assertFileContents(t, path, source)
		if !preview.DryRun || !preview.Changed || !reflect.DeepEqual(preview.Renames, map[string]string{"J1": "E1", "J2": "E2"}) || !strings.Contains(preview.After, ";E=61;") {
			t.Fatal(preview)
		}
		ergoCommand(t, path, "--apply-token", preview.PlanToken)
		after := argfile.Load(path).Document
		if !reflect.DeepEqual(before.Statements, after.Statements) || after.Title != "J1" || after.Junctors[0].ID != "E2" || after.Junctors[1].ID != "E1" || after.Defeats[0].JunctorID != "E1" || after.Defeats[1] != before.Defeats[1] || !reflect.DeepEqual(before.Junctors[2:], after.Junctors[2:]) || argument.NextJunctorID(after) != "E61" {
			t.Fatal(after)
		}
		if custom, _ := after.MetadataValue("custom"); custom != "J2" {
			t.Fatal(after.Metadata)
		}
	}
}

func TestConvertErgoBlocked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.arg")
	legacy := string(ergoFixture(t, "legacy.cludia"))
	for _, source := range []string{string(ergoFixture(t, "distinct.cludia")), strings.ReplaceAll(legacy, "P1", "E7")} {
		writeProcessFixture(t, path, source)
		for _, args := range [][]string{{"--dry-run"}, {"--apply-token", "wrong"}} {
			data := singleSourceCommand(t, path, "ergo_id_collision", append([]string{"convert-ergo", path}, args...)...)
			if !bytes.Contains(data, []byte("J7 to E7")) || bytes.Contains(data, []byte("plan_token")) {
				t.Fatal(string(data))
			}
		}
	}
	writeProcessFixture(t, path, legacy)
	plan := ergoCommand(t, path, "--dry-run")
	writeProcessFixture(t, path, legacy+"\n")
	singleSourceCommand(t, path, "ergo_plan_stale", "convert-ergo", path, "--apply-token", plan.PlanToken)
	writeProcessFixture(t, path, strings.Replace(legacy, "J=50", "J=0", 1))
	singleSourceCommand(t, path, "next_ids_invalid", "convert-ergo", path, "--apply-token", plan.PlanToken)
}

func TestConvertErgoGroundedLoop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.arg")
	writeProcessFixture(t, path, strings.Replace(string(ergoFixture(t, "loop.cludia")), "#J7(", "#J8(", 1))
	plan := ergoCommand(t, path, "--dry-run")
	if !reflect.DeepEqual(plan.Renames, map[string]string{"J8": "E8"}) {
		t.Fatal(plan)
	}
	ergoCommand(t, path, "--apply-token", plan.PlanToken)
	out := filepath.Join(t.TempDir(), "out.arg")
	singleSourceCommand(t, path, "", "export", path, "--root", "C1", "--output", out)
	d := argfile.Load(out).Document
	if d.Junctors[0].Connector != argument.ConnectorOR || d.Junctors[1].ID != "E8" || d.Junctors[3].ID != "backup" || d.Defeats[0].JunctorID != "E07" {
		t.Fatal(d)
	}
}

func TestConvertErgoCounterOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "counter.arg")
	writeProcessFixture(t, path, "argument empty \"One statement\"\nmeta profile=\"workspace\"\npremise P1 ::T \"J7\"\n")
	plan := ergoCommand(t, path, "--dry-run")
	if len(plan.Renames) != 0 || !plan.Changed || !strings.HasSuffix(plan.After, "E=1") {
		t.Fatal(plan)
	}
	ergoCommand(t, path, "--apply-token", plan.PlanToken)
	d := argfile.Load(path).Document
	if profile, _ := d.MetadataValue("profile"); profile != "cludia" || argument.NextJunctorID(d) != "E1" {
		t.Fatal(d)
	}
}

func TestConvertErgoReceiptAndInterchange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.cludia")
	input := string(ergoFixture(t, "legacy.cludia"))
	writeProcessFixture(t, path, input)
	preview := singleSourceCommand(t, path, "", "convert-ergo", path, "--dry-run")
	assertFileContents(t, path, input)
	var plan ergoOutput
	if err := json.Unmarshal(preview, &plan); err != nil {
		t.Fatal(err)
	}
	applied := singleSourceCommand(t, path, "", "convert-ergo", path, "--apply-token", plan.PlanToken)
	for name, data := range map[string][]byte{"preview": preview, "apply": applied} {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(data, &object); err != nil {
			t.Fatal(err)
		}
		assertExactKeys(t, object, "schema_version", "action", "dry_run", "changed", "profile", "document", "inferenceRenames", "proposed_renames", "next_ids_before", "next_ids_after", "plan_token", "changes", "diagnostics")
		if !bytes.Equal(data, ergoFixture(t, "converted."+name+".json")) {
			t.Fatal(string(data))
		}
	}
	assertFileContents(t, path, string(ergoFixture(t, "converted.cludia")))
	for _, args := range [][]string{{"list", path}, {"component", path, "C1"}, {"root", path, "C1"}} {
		if data := singleSourceCommand(t, path, "", args...); !bytes.Equal(data, ergoFixture(t, "ergo."+args[0]+".json")) {
			t.Fatal(string(data))
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if data := singleSourceCommand(t, path, "", "convert-ergo", path, "--dry-run"); !bytes.Equal(data, ergoFixture(t, "converted.repeat.json")) {
		t.Fatal(string(data))
	}
	repeat := ergoCommand(t, path, "--dry-run")
	if repeat.Changed || len(repeat.Changes) != 0 || len(repeat.Proposed) != 0 || !reflect.DeepEqual(repeat.Renames, plan.Renames) {
		t.Fatal(repeat)
	}
	if got := ergoCommand(t, path, "--apply-token", repeat.PlanToken); got.Changed || !reflect.DeepEqual(got.Renames, repeat.Renames) || len(got.Proposed) != 0 {
		t.Fatal(got)
	}
	if again, err := os.Stat(path); err != nil || !os.SameFile(info, again) {
		t.Fatal("repeat replaced file", err)
	}
}

func TestConvertErgoAtomicFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.cludia")
	writeProcessFixture(t, path, string(ergoFixture(t, "legacy.cludia")))
	plan := ergoCommand(t, path, "--dry-run")
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	if probe, err := os.CreateTemp(dir, "probe"); err == nil {
		probe.Close()
		t.Skip("directory permissions do not prevent writes here")
	}
	singleSourceCommand(t, path, "ergo_save_failed", "convert-ergo", path, "--apply-token", plan.PlanToken)
}

func TestErgoHistoryLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "converted.cludia")
	writeProcessFixture(t, path, string(ergoFixture(t, "converted.cludia")))
	check := func(want map[string]string, next string) {
		t.Helper()
		preview := ergoCommand(t, path, "--dry-run")
		if preview.Changed || len(preview.Proposed) != 0 || !reflect.DeepEqual(preview.Renames, want) || argument.NextJunctorID(argfile.Load(path).Document) != next {
			t.Fatal(preview)
		}
		if strings.HasPrefix(preview.After, "v2;") != (len(want) > 0) {
			t.Fatal(preview.After)
		}
	}
	full := map[string]string{"J42": "E42", "J7": "E7"}
	check(full, "E50")
	singleSourceCommand(t, path, "", "add", path, "--text", "An additional premise.")
	singleSourceCommand(t, path, "", "add-source", path, "E42", "--source", "P2")
	batch := writeBatchInput(t, `{"schema_version":2,"statements":[],"derivations":[{"key":"new","sources":[{"id":"P1"}],"target":{"id":"C1"},"allow_single_source":true}],"defeats":[]}`)
	singleSourceCommand(t, path, "", "add-batch", path, "--input", batch)
	check(full, "E51")
	singleSourceCommand(t, path, "", "remove-junctor", path, "E42", "--dry-run")
	check(full, "E51")
	singleSourceCommand(t, path, "", "remove-junctor", path, "E42")
	check(map[string]string{"J7": "E7"}, "E51")
	singleSourceCommand(t, path, "", "remove-counterpoint", path, "CP1")
	singleSourceCommand(t, path, "", "delete", path, "C1")
	check(map[string]string{}, "E51")
	singleSourceCommand(t, path, "", "derive", path, "--source", "P1", "--source", "P2", "--target-text", "A new result.")
	check(map[string]string{}, "E52")
}

func TestErgoHistorySlicesAndReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.cludia")
	// Imported J9 is new to this history-bearing file. E8 has no predecessor.
	source := string(ergoFixture(t, "converted.cludia")) + `
premise P2 ::T "Additional premise"
lemma L1 "Additional result"
 <- AND#J9(P2); AND#E8(P2)
`
	writeProcessFixture(t, path, source)
	plan := ergoCommand(t, path, "--dry-run")
	if !reflect.DeepEqual(plan.Proposed, map[string]string{"J9": "E9"}) || !reflect.DeepEqual(plan.Renames, map[string]string{"J9": "E9", "J42": "E42", "J7": "E7"}) {
		t.Fatal(plan)
	}
	ergoCommand(t, path, "--apply-token", plan.PlanToken)
	for _, args := range [][]string{{"component", path, "C1"}, {"root", path, "C1"}} {
		if data := singleSourceCommand(t, path, "", args...); !bytes.Equal(data, ergoFixture(t, "ergo."+args[0]+".json")) {
			t.Fatal(string(data))
		}
	}
	out := filepath.Join(t.TempDir(), "export.arg")
	singleSourceCommand(t, path, "", "export", path, "--root", "C1", "--output", out)
	exported := argfile.Load(out).Document
	if _, ok := exported.MetadataValue(argument.NextIDsMetadataKey); ok || len(exported.Junctors) != 2 || exported.Defeats[0].JunctorID != "E7" {
		t.Fatal(exported)
	}
	choices := []string{"replace", path, "L1", "--with", "C1", "--remove-justification", "E9"}
	var replace replacementOutput
	if err := json.Unmarshal(singleSourceCommand(t, path, "", append(choices, "--dry-run")...), &replace); err != nil || !replace.Applicable {
		t.Fatal(replace, err)
	}
	singleSourceCommand(t, path, "", append(choices, "--apply-token", replace.PlanToken)...)
	if got := ergoCommand(t, path, "--dry-run"); !reflect.DeepEqual(got.Renames, map[string]string{"J42": "E42", "J7": "E7"}) {
		t.Fatal(got)
	}
}

func TestErgoHistoryRenumber(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
		keep                map[string]string
		lost                []string
	}{
		{"swap", "J2", "J1", map[string]string{}, []string{"E1", "E2"}},
		{"partial", "J1", "J7", map[string]string{"J1": "E1"}, []string{"E7"}},
		{"unchanged", "J1", "J2", map[string]string{"J1": "E1", "J2": "E2"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "case.arg")
			input := strings.NewReplacer("#J42", "#"+tc.first, "#J7", "#"+tc.second, "inference J7", "inference "+tc.second, "P1", "P9").Replace(string(ergoFixture(t, "legacy.cludia")))
			writeProcessFixture(t, path, input)
			plan := ergoCommand(t, path, "--dry-run")
			ergoCommand(t, path, "--apply-token", plan.PlanToken)
			var receipt renumberOutput
			for _, args := range [][]string{{"--dry-run"}, {"--apply-token", ""}} {
				if len(args) == 2 {
					args[1] = receipt.PlanToken
				}
				data := singleSourceCommand(t, path, "", append([]string{"renumber", path}, args...)...)
				if err := json.Unmarshal(data, &receipt); err != nil {
					t.Fatal(err)
				}
				var lost []string
				for _, d := range receipt.Diagnostics {
					if d.Code == "ergo_history_removed" {
						lost = append(lost, d.Element)
					}
				}
				if !reflect.DeepEqual(lost, tc.lost) {
					t.Fatal(receipt)
				}
			}
			got := ergoCommand(t, path, "--dry-run")
			if got.Changed || !reflect.DeepEqual(got.Renames, tc.keep) || argfile.Load(path).Document.Defeats[0].JunctorID != "E2" {
				t.Fatal(got)
			}
		})
	}
}

func TestErgoInvalidHistory(t *testing.T) {
	original := string(ergoFixture(t, "converted.cludia"))
	for _, bad := range []string{"", "J7", "J7:E8", "J07:E07", "J7:E7,J7:E7", "J42:E7,J7:E7", "J0:E0", "J9:E9", "J7:E7,", "J999999999999999999999:E999999999999999999999"} {
		path := filepath.Join(t.TempDir(), "invalid.cludia")
		writeProcessFixture(t, path, strings.Replace(original, "J42:E42,J7:E7", bad, 1))
		singleSourceCommand(t, path, "next_ids_invalid", "convert-ergo", path, "--dry-run")
	}
	for _, bad := range []string{
		strings.Replace(original, "v2;", "v1;", 1),
		strings.Replace(original, "E=50", "J=50", 1),
		original + "\npremise J7 ::T \"Conflict\"\n",
		original + "\n <- AND#J7(P1)\n",
		strings.Replace(strings.ReplaceAll(original, "P1", "E9"), "J42:E42", "J9:E9", 1),
	} {
		path := filepath.Join(t.TempDir(), "invalid.cludia")
		writeProcessFixture(t, path, bad)
		singleSourceCommand(t, path, "next_ids_invalid", "renumber", path, "--dry-run")
		singleSourceCommand(t, path, "next_ids_invalid", "add", path, "--text", "Blocked")
	}
}

func TestErgoNativeHasNoHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ergo.cludia")
	source := string(ergoFixture(t, "ergo.cludia"))
	writeProcessFixture(t, path, source)
	plan := ergoCommand(t, path, "--dry-run")
	if plan.Changed || len(plan.Renames) != 0 || len(plan.Proposed) != 0 || !strings.HasPrefix(plan.After, "v1;") {
		t.Fatal(plan)
	}
	ergoCommand(t, path, "--apply-token", plan.PlanToken)
	assertFileContents(t, path, source)
}
