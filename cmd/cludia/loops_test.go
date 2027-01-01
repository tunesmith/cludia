// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunesmith/cludia/internal/argfile"
	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/evaluation"
)

func TestGroundedLoopLifecycle(t *testing.T) {
	path := twoPremiseWorkspace(t)
	call := func(cmd string, args ...string) []byte {
		return singleSourceCommand(t, path, "", append([]string{cmd, path}, args...)...)
	}
	batch := `{"schema_version":2,"statements":[{"key":"a","text":"First result"},{"key":"b","text":"Second result"}],
 "derivations":[
 {"key":"forward","sources":[{"key":"a"}],"target":{"key":"b"},"allow_single_source":true},
 {"key":"back","sources":[{"key":"b"}],"target":{"key":"a"},"allow_single_source":true},
 {"key":"one","sources":[{"id":"P1"}],"target":{"key":"a"},"allow_single_source":true},
 {"key":"two","sources":[{"id":"P2"}],"target":{"key":"b"},"allow_single_source":true}
 ],"defeats":[]}`
	bad := writeBatchInput(t, strings.Replace(batch, `{"id":"P2"}`, `{"key":"a"}`, 1))
	for _, args := range [][]string{{"--dry-run"}, {}} {
		singleSourceCommand(t, path, "relation_cycle", append([]string{"add-batch", path, "--input", bad}, args...)...)
	}
	input := writeBatchInput(t, batch)
	call("add-batch", "--input", input, "--dry-run")
	call("add-batch", "--input", input)
	d := argfile.Load(path).Document
	j, _ := d.Junctor("E3")
	a := j.Target
	j, _ = d.Junctor("E4")
	b := j.Target
	check := func(want evaluation.Status, truth argument.Truth, exportable bool) {
		t.Helper()
		var root rootedOutput
		if err := json.Unmarshal(call("root", a), &root); err != nil {
			t.Fatal(err)
		}
		if root.SchemaVersion != 3 || root.Exportable != exportable || len(root.Document.Junctors) != 4 || len(root.Document.Statements) != 4+len(root.Document.Defeats) {
			t.Fatal(root)
		}
		var ledger ledgerOutput
		if err := json.Unmarshal(call("ledger", a), &ledger); err != nil {
			t.Fatal(err)
		}
		if len(ledger.Rows) != 4 {
			t.Fatal(ledger)
		}
		row := ledger.Rows[3]
		if row.Statement.ID != a || row.EffectiveTruth != truth || row.Challenged != (truth != argument.TruthTrue) || len(row.Derivations) != 2 {
			t.Fatal(row)
		}
		found := false
		for _, j := range row.Derivations {
			if j.ID == "E2" {
				found = j.Status == want && (want != evaluation.Circular || strings.Join(j.CircularSources, ",") == b)
			}
		}
		if !found {
			t.Fatal(row)
		}
	}
	check(evaluation.Independent, argument.TruthTrue, true)
	call("undercut", "E4", "--text", "Exception to the second ground")
	check(evaluation.Circular, argument.TruthTrue, false)
	var human bytes.Buffer
	if err := run([]string{"ledger", path, a}, &human, &human); err != nil || !strings.Contains(human.String(), "circular") {
		t.Fatal(err, human.String())
	}
	singleSourceCommand(t, path, "relation_cycle", "add-source", path, "E1", "--source", "P1", "--dry-run")
	singleSourceCommand(t, path, "relation_cycle", "add-source", path, "E1", "--source", "P1")
	call("undercut", "E3", "--text", "Exception to the first ground")
	check(evaluation.Unsupported, argument.TruthUnknown, false)
	call("validate")
	out := filepath.Join(t.TempDir(), "root.arg")
	singleSourceCommand(t, path, "relation_cycle", "export", path, "--output", out, "--root", a)
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("invalid export wrote a file")
	}
	call("counterpoint", "CP1", "--text", "Second ground restored")
	call("counterpoint", "CP2", "--text", "First ground restored")
	check(evaluation.Independent, argument.TruthTrue, true)
	call("export", "--output", out, "--root", a)
	path = out
	call("validate", "--profile", "concludia")
	check(evaluation.Independent, argument.TruthTrue, true)
	call("edit", "P1", "--truth", "F")
	singleSourceCommand(t, path, "relation_cycle", "validate", path, "--profile", "concludia")
	call("edit", "P1", "--truth", "T")
	check(evaluation.Independent, argument.TruthTrue, true)
}

func TestLoopInterchange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "import.arg")
	writeProcessFixture(t, path, `argument loop "Loop"
premise P1 ::T "First ground"
premise P2 ::T "Second ground"
premise P3 ::T "Objection evidence"
conclusion L1 "First result"
 <- OR#J1(L2,P1); AND#J2(P1); AND#J3(P1)
lemma L2 "Second result"
 <- AND#J4(L1); AND#J5(P2)
undercut CP1 ::U "Objection" -> inference J2:target L1
 <- AND#J6(P3)
counterpoint CP2 ::T "Reply" -> counterpoint CP1
counterpoint CP3 ::T "Reply to reply" -> counterpoint CP2
`)
	// With L1 withheld, J4 cannot prove L2, but P2 can. With L2
	// withheld, the other branch of the OR still establishes L1.
	out := path + ".export"
	singleSourceCommand(t, path, "", "export", path, "--root", "L1", "--output", out)
	for _, f := range []string{path, out} {
		var root rootedOutput
		if err := json.Unmarshal(singleSourceCommand(t, f, "", "root", f, "L1"), &root); err != nil {
			t.Fatal(err)
		}
		if !root.Exportable || len(root.Document.Statements) != 8 || len(root.Document.Junctors) != 6 || len(root.Document.Defeats) != 3 {
			t.Fatal(root)
		}
		if j, ok := root.Document.Junctor("J1"); !ok || j.Connector != argument.ConnectorOR || strings.Join(j.Sources, ",") != "L2,P1" {
			t.Fatal(j)
		}
		for _, j := range root.Evaluation.Junctors {
			want := evaluation.Independent
			if j.ID == "J2" {
				want = evaluation.Defeated
			}
			if j.Status != want {
				t.Fatal(j)
			}
		}
	}
	// A lost ground leaves a circular return path, even though L1 and L2 remain true.
	singleSourceCommand(t, out, "", "edit", out, "P1", "--truth", "F")
	var selected ledgerOutput
	if err := json.Unmarshal(singleSourceCommand(t, out, "", "ledger", out, "L1", "--inference", "J1"), &selected); err != nil {
		t.Fatal(err)
	}
	// L2 still has P2, so the OR stays independent. J4 is now circular.
	if selected.SelectedInference.Status != evaluation.Independent {
		t.Fatal(selected)
	}
	if err := json.Unmarshal(singleSourceCommand(t, out, "", "ledger", out, "L2", "--inference", "J4"), &selected); err != nil {
		t.Fatal(err)
	}
	if selected.SelectedInference.Status != evaluation.Circular || !selected.SelectedInference.OtherRoutesAffectTruth {
		t.Fatal(selected)
	}
}
