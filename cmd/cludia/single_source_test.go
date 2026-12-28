// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunesmith/cludia/internal/argfile"
	"github.com/tunesmith/cludia/internal/argument"
)

func singleSourceCommand(t *testing.T, path, failure string, args ...string) []byte {
	t.Helper()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	err = run(append(args, "--json"), &out, &stderr)
	if failure != "" {
		assertFileContents(t, path, string(before))
		var response failureOutput
		if !errors.Is(err, errValidationFailed) || json.Unmarshal(out.Bytes(), &response) != nil {
			t.Fatalf("%v: %v %s %s", args, err, out.String(), stderr.String())
		}
		assertDiagnostic(t, response.Diagnostics, failure)
	} else if err != nil || !json.Valid(out.Bytes()) {
		t.Fatalf("%v: %v %s %s", args, err, out.String(), stderr.String())
	}
	return out.Bytes()
}

func TestSingleSourceAuthorRepairAndRemoval(t *testing.T) {
	path := twoPremiseWorkspace(t)
	singleSourceCommand(t, path, "derive_sources_too_few", "derive", path, "--source", "P1", "--target-text", "One")
	singleSourceCommand(t, path, "", "derive", path, "--source", "P1", "--target-text", "One", "--allow-single-source")
	singleSourceCommand(t, path, "", "challenge", path, "L1", "--text", "Exception")
	singleSourceCommand(t, path, "junctor_sources_too_few", "remove-source", path, "J1", "--source", "P1")
	singleSourceCommand(t, path, "junctor_has_undercuts", "remove-junctor", path, "J1")
	singleSourceCommand(t, path, "statement_has_defeats", "delete", path, "P1")
	singleSourceCommand(t, path, "", "replace-source", path, "J1", "--from", "P1", "--to", "P2")
	singleSourceCommand(t, path, "", "add-source", path, "J1", "--source", "P1")
	singleSourceCommand(t, path, "junctor_sources_too_few", "remove-source", path, "J1", "--source", "P2")
	singleSourceCommand(t, path, "relation_cycle", "derive", path, "--allow-single-source", "--source", "L1", "--target", "P1")
	doc := argfile.Load(path).Document
	if got := doc.Junctors[0]; got.ID != "J1" || strings.Join(got.Sources, ",") != "P2,P1" || doc.Defeats[0].JunctorID != "J1" {
		t.Fatal(doc)
	}
	singleSourceCommand(t, path, "", "remove-counterpoint", path, "CP1")
	singleSourceCommand(t, path, "", "remove-junctor", path, "J1")
	singleSourceCommand(t, path, "", "derive", path, "--allow-single-source", "--source", "P2", "--target", "L1")
	if got := argfile.Load(path).Document.Junctors[0].ID; got != "J2" {
		t.Fatal(got)
	}
}

func TestBatchSingleSourceOptInAndScopedDefeat(t *testing.T) {
	path := twoPremiseWorkspace(t)
	input := filepath.Join(t.TempDir(), "batch.json")
	const batch = `{"schema_version":2,
 "statements":[{"key":"result","text":"Result"},{"key":"objection","text":"Exception","role":"counterpoint"}],
 "derivations":[
 {"key":"first","sources":[{"id":"P1"}],"target":{"key":"result"},"allow_single_source":true},
 {"key":"second","sources":[{"id":"P1"}],"target":{"key":"result"},"allow_single_source":false}],
 "defeats":[{"from":{"key":"objection"},"scope":"inference","target":{"key":"second"}}]}`
	writeProcessFixture(t, input, batch)
	singleSourceCommand(t, path, "derive_sources_too_few", "add-batch", path, "--input", input)
	writeProcessFixture(t, input, strings.Replace(batch, "false", "true", 1))
	singleSourceCommand(t, path, "", "add-batch", path, "--input", input)
	singleSourceCommand(t, path, "challenge_inference_ambiguous", "challenge", path, "L1", "--text", "Which?")
	for _, id := range []string{"J1", "J2"} {
		var ledger ledgerOutput
		data := singleSourceCommand(t, path, "", "ledger", path, "L1", "--inference", id)
		if err := json.Unmarshal(data, &ledger); err != nil {
			t.Fatal(err)
		}
		selected := ledger.SelectedInference
		if selected == nil || selected.Junctor.ID != id || selected.DisabledByUndercut != (id == "J2") || selected.OtherRoutesAffectTruth != (id == "J2") || len(ledger.Rows) != 2 || ledger.Rows[1].EffectiveTruth != argument.TruthTrue {
			t.Fatal(string(data))
		}
	}
	singleSourceCommand(t, path, "", "counterpoint", path, "CP1", "--text", "Reply")
	singleSourceCommand(t, path, "", "counterpoint", path, "CP2", "--text", "Further exception")
	output := filepath.Join(t.TempDir(), "root.arg")
	singleSourceCommand(t, path, "", "export", path, "--root", "L1", "--output", output)
	doc := argfile.Load(output).Document
	if len(doc.Statements) != 5 || len(doc.Junctors) != 2 || len(doc.Defeats) != 3 || doc.Defeats[0].JunctorID != "J2" || doc.Defeats[2].To != "CP2" {
		t.Fatal(doc)
	}
}

func TestSingleSourceInvalidFilesCannotBeMutated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.arg")
	for clause, code := range map[string]string{
		"AND()": "support_sources_empty", "AND(P1,)": "support_sources_empty", "OR(P1)": "junctor_sources_too_few",
		"OR#J1(P1)": "junctor_sources_too_few", "AND(P1,first)": "junctor_source_duplicate", "AND(L1)": "support_self",
		"AND#J1(P1); AND#J1(P1)": "junctor_id_duplicate", "AND(unknown)": "reference_unknown",
		"AND#J1(P1)\nundercut CP1 ::T \"Invalid\" -> inference J1:target P1":               "defeat_inference_target_mismatch",
		"AND#J1(P1)\nundercut CP1 ::U \"Circular\" -> inference J1:target L1\n <- AND(L1)": "relation_cycle",
	} {
		writeProcessFixture(t, path, `argument invalid "Invalid"
meta profile="cludia"
premise P1:first ::T "One"
lemma L1 "Result"
 <- `+clause)
		singleSourceCommand(t, path, code, "add", path, "--text", "New premise")
	}
}

func TestLegacyUndercutSurvivesEditAndExport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.arg")
	const input = `argument legacy "Legacy"
meta profile="cludia", custom="keep", cludia-next-ids="v1;P=4;L=2;C=1;CP=2;J=12"
premise P1 ::T "First"
premise P2 ::F "Second"
premise P3 ::U "Isolated"
lemma L1 "Result"
  <- AND(P1); AND(P1, P2)
undercut CP1 ::T "Exception" -> inference J1:target L1
`
	writeProcessFixture(t, path, input)
	var root rootedOutput
	if err := json.Unmarshal(singleSourceCommand(t, path, "", "root", path, "L1"), &root); err != nil {
		t.Fatal(err)
	}
	assertDiagnostic(t, root.Diagnostics, "inference_reference_ambiguous")
	assertFileContents(t, path, input)
	singleSourceCommand(t, path, "", "derive", path, "--allow-single-source", "--source", "P2", "--target", "L1")
	doc := argfile.Load(path).Document
	if len(doc.Junctors) != 3 || doc.Junctors[0].ID != "J12" || doc.Junctors[1].ID != "J1" || doc.Junctors[2].ID != "J13" || doc.Defeats[0].JunctorID != "J1" || len(doc.Statements) != 5 {
		t.Fatal(doc)
	}
	if value, _ := doc.MetadataValue("custom"); value != "keep" {
		t.Fatal(doc.Metadata)
	}
	if next, _ := doc.MetadataValue(argument.NextIDsMetadataKey); !strings.HasSuffix(next, "J=14") {
		t.Fatal(next)
	}
	output := filepath.Join(t.TempDir(), "result.arg")
	singleSourceCommand(t, path, "", "export", path, "--root", "L1", "--output", output)
	data, err := os.ReadFile(output)
	if err != nil || !strings.Contains(string(data), "AND#J12(P1)") || !strings.Contains(string(data), "AND#J1(P1, P2)") || !strings.Contains(string(data), "inference J1:target L1") || strings.Contains(string(data), "P3") {
		t.Fatalf("%v: %s", err, data)
	}
}
