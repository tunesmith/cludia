// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package evaluation

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/tunesmith/cludia/internal/argument"
)

func rule(id, target string, sources ...string) argument.Junctor {
	return argument.Junctor{ID: id, Target: target, Sources: sources, Connector: argument.ConnectorAND}
}

// Same labels and links as Concludia 0.74.3 ScholiumExample. Poison
// every derived cache to check fresh evaluations after a loss of proof.
func scholium() *argument.Document {
	d := &argument.Document{Junctors: []argument.Junctor{
		rule("J8", "L8", "L5", "P7", "L7"), rule("J9", "L9", "L8", "L1"),
		rule("J10", "L10", "L9", "L3"), rule("J11", "L11", "L4", "L10"),
		rule("J12", "L11", "P4", "P1"), rule("J13", "L12", "L11"),
		rule("J14", "L13", "P9", "L12"), rule("J18", "L16", "A", "L13"),
		rule("J19", "L8", "B", "L16", "C"), rule("J20", "D", "L8"),
		rule("J21", "E", "D"), rule("J22", "E", "L1"),
	}}
	incoming := incomingSupport(d)
	seen := map[string]bool{}
	for _, j := range d.Junctors {
		for _, id := range append(slices.Clone(j.Sources), j.Target) {
			if seen[id] {
				continue
			}
			seen[id] = true
			role := argument.RolePremise
			if incoming[id] > 0 {
				role = argument.RoleLemma
			}
			d.Statements = append(d.Statements, statement(id, role, argument.TruthTrue))
		}
	}
	return d
}

func attack(d *argument.Document, id string, defeat argument.Defeat) {
	d.Statements = append(d.Statements, statement(id, argument.RoleCounterpoint, argument.TruthTrue))
	defeat.From = id
	d.Defeats = append(d.Defeats, defeat)
}

func TestScholium(t *testing.T) {
	// Exercise absent, effective and answered attacks in all 27 combinations.
	for trial := 0; trial < 27; trial++ {
		d := scholium()
		cut := map[string]bool{}
		for i, id := range []string{"J8", "J12", "J19"} {
			state := trial / []int{1, 3, 9}[i] % 3
			if state == 0 {
				continue
			}
			j, _ := d.Junctor(id)
			attack(d, "CP"+id, argument.Defeat{Scope: argument.DefeatInference, JunctorID: id, AtTarget: j.Target})
			if state == 2 {
				attack(d, "R"+id, argument.Defeat{Scope: argument.DefeatCounterpoint, To: "CP" + id})
			} else {
				cut[id] = true
			}
		}
		r, err := Evaluate(d)
		if err != nil {
			t.Fatal(err)
		}
		unsupported := cut["J8"] && cut["J12"] && !cut["J19"]
		failed := cut["J8"] && cut["J19"]
		for _, v := range r.Statements {
			if v.TruthSource != TruthDerived {
				continue
			}
			want := argument.TruthTrue
			var warning Status
			early := slices.Contains([]string{"L8", "L9", "L10", "D"}, v.ID)
			switch {
			case v.ID == "E":
			case unsupported:
				want = argument.TruthUnknown
				warning = Unsupported
				if v.ID == "D" {
					warning = Downstream
				}
			case failed && (early || cut["J12"]):
				want = argument.TruthFalse
			case !cut["J19"] && ((cut["J12"] && v.ID == "L8") || (cut["J8"] && v.ID == "L11")):
				warning = Circular
			}
			if v.EffectiveTruth != want || v.ProofWarning != warning || r.TruthChangedByDefeat(v.ID) != (want != argument.TruthTrue) {
				t.Fatalf("%v: %+v want %s %s", cut, v, want, warning)
			}
		}
		for _, j := range r.Junctors {
			want := Independent
			var via []string
			switch {
			case cut[j.ID]:
				want = Defeated
			case unsupported && j.Target != "D" && j.Target != "E":
				want = Unsupported
			case j.ID != "J22" && (unsupported || (failed && (cut["J12"] || slices.Contains([]string{"J9", "J10", "J11", "J20", "J21"}, j.ID)))):
				want = Unproven
			case !cut["J19"] && cut["J12"] && j.ID == "J19":
				want = Circular
				via = []string{"L16"}
			case !cut["J19"] && cut["J8"] && j.ID == "J11":
				want = Circular
				via = []string{"L10"}
			}
			if j.Status != want || !slices.Equal(j.CircularSources, via) {
				t.Fatalf("%v: %+v want %s %v", cut, j, want, via)
			}
		}
	}
}

func TestObjectionProofAndFeedback(t *testing.T) {
	d := scholium()
	attack(d, "CP", argument.Defeat{Scope: argument.DefeatInference, JunctorID: "J8", AtTarget: "L8"})
	d.Junctors = append(d.Junctors, rule("JC", "CP", "P1"))
	attack(d, "R", argument.Defeat{Scope: argument.DefeatInference, JunctorID: "JC", AtTarget: "CP"})
	r, err := Evaluate(d)
	if err != nil {
		t.Fatal(err)
	}
	assertAcceptance(t, r, "CP", AcceptanceOut)
	assertStatementTruth(t, r, "CP", argument.TruthFalse, TruthDerived)
	if j, _ := r.Junctor("J8"); j.Status != Independent {
		t.Fatal(j)
	}
	d.Junctors[len(d.Junctors)-1].Sources = []string{"L8"}
	if _, err := Evaluate(d); err == nil {
		t.Fatal("rebutted feedback")
	}
	d.Junctors[len(d.Junctors)-1].Sources = []string{"P7"}
	d.Defeats[0] = argument.Defeat{From: "CP", Scope: argument.DefeatPremise, To: "P7"}
	p, _ := d.Statement("P7")
	p.Truth = argument.TruthFalse
	if _, err := Evaluate(d); err == nil {
		t.Fatal("premise feedback")
	}
}

// Enumerate all Boolean fixed points independently of the production
// solver. Intersection gives necessary truth, union gives possible truth.
func TestFixedPointOracle(t *testing.T) {
	rng := rand.New(rand.NewSource(1717))
	nodes := []string{"A", "B", "C", "D"}
	for trial := 0; trial < 400; trial++ {
		d := &argument.Document{Statements: []argument.Statement{
			statement("T", argument.RolePremise, argument.TruthTrue), statement("U", argument.RolePremise, argument.TruthUnknown), statement("F", argument.RolePremise, argument.TruthFalse)}}
		for i, id := range nodes {
			d.Statements = append(d.Statements, statement(id, argument.RoleLemma, argument.TruthFalse))
			src := nodes[(i+3)%4]
			if trial >= 200 && i == 0 {
				src = "T"
			}
			d.Junctors = append(d.Junctors, rule("base"+id, id, src))
		}
		for i := 0; i < 6; i++ {
			k := rng.Intn(4)
			n := 4
			if trial >= 200 {
				n = k
			}
			inputs := append([]string{"T", "U", "F"}, nodes[:n]...)
			rng.Shuffle(len(inputs), func(i, j int) { inputs[i], inputs[j] = inputs[j], inputs[i] })
			j := rule(fmt.Sprint("J", i), nodes[k], inputs[:2+rng.Intn(2)]...)
			if rng.Intn(2) == 1 {
				j.Connector = argument.ConnectorOR
			}
			d.Junctors = append(d.Junctors, j)
		}
		cut := ""
		if trial%2 == 0 {
			j := d.Junctors[rng.Intn(len(d.Junctors))]
			cut = j.ID
			attack(d, "CP", argument.Defeat{Scope: argument.DefeatInference, JunctorID: cut, AtTarget: j.Target})
		}
		satisfied := func(j argument.Junctor, m map[string]bool) bool {
			all := j.Connector == argument.ConnectorAND
			for _, src := range j.Sources {
				if m[src] != all {
					return !all
				}
			}
			return all
		}
		bounds := func(u bool, omit string) (map[string]bool, map[string]bool) {
			low, high := map[string]bool{}, map[string]bool{}
			count := 0
			for mask := 0; mask < 16; mask++ {
				m := map[string]bool{"T": true, "F": false, "U": u}
				for i, id := range nodes {
					m[id] = mask&(1<<i) != 0
				}
				derived := map[string]bool{}
				for _, j := range d.Junctors {
					if j.ID != cut && j.Target != omit && satisfied(j, m) {
						derived[j.Target] = true
					}
				}
				valid := true
				for _, id := range nodes {
					if m[id] != derived[id] {
						valid = false
					}
				}
				if !valid {
					continue
				}
				for id, b := range m {
					low[id] = (count == 0 || low[id]) && b
					high[id] = high[id] || b
				}
				count++
			}
			if count == 0 {
				t.Fatal("no fixed point")
			}
			return low, high
		}
		lo, maybe := bounds(false, "")
		_, hi := bounds(true, "")
		for pass := 0; pass < 2; pass++ {
			slices.Reverse(d.Statements)
			slices.Reverse(d.Junctors)
			r, err := Evaluate(d)
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range nodes {
				v, _ := r.Statement(id)
				want := argument.TruthUnknown
				if lo[id] {
					want = argument.TruthTrue
				} else if !hi[id] {
					want = argument.TruthFalse
				}
				if v.EffectiveTruth != want || (v.ProofWarning == Unsupported || v.ProofWarning == Downstream) != (lo[id] != maybe[id]) {
					t.Fatalf("trial %d %+v expected %s", trial, v, want)
				}
				without, _ := bounds(false, id)
				for _, j := range d.Junctors {
					if j.ID == cut || j.Target != id {
						continue
					}
					use, _ := r.Junctor(j.ID)
					independent := satisfied(j, without)
					if (use.Status == Independent) != independent || (use.Status == Circular) != (satisfied(j, lo) && !independent) {
						t.Fatalf("trial %d %+v", trial, use)
					}
				}
			}
		}
	}
}

func TestLongGroundedRing(t *testing.T) {
	const n = 10000
	d := &argument.Document{Statements: []argument.Statement{statement("P", argument.RolePremise, argument.TruthTrue)}, Junctors: []argument.Junctor{rule("G", "L0", "P")}}
	for i := 0; i < n; i++ {
		id := fmt.Sprint("L", i)
		d.Statements = append(d.Statements, statement(id, argument.RoleLemma, argument.TruthUnknown))
		d.Junctors = append(d.Junctors, rule(fmt.Sprint("J", i), id, fmt.Sprint("L", (i+n-1)%n)))
	}
	r, err := Evaluate(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range r.Junctors {
		if (j.Status == Circular) != (j.ID == "J0") || j.EffectiveTruth != argument.TruthTrue {
			t.Fatal(j)
		}
	}
}

func TestSelfSupportAndAlternativeOR(t *testing.T) {
	d := truthDocument()
	d.Junctors = append(d.Junctors, rule("self", "L1", "L1"), argument.Junctor{ID: "either", Target: "L1", Connector: argument.ConnectorOR, Sources: []string{"L1", "P3"}})
	for _, truth := range []argument.Truth{argument.TruthTrue, argument.TruthUnknown, argument.TruthFalse} {
		d.Statements[2].Truth = truth
		r, err := Evaluate(d)
		if err != nil {
			t.Fatal(err)
		}
		assertStatementTruth(t, r, "L1", argument.TruthTrue, TruthDerived)
		if j, _ := r.Junctor("self"); j.Status != Circular || !slices.Equal(j.CircularSources, []string{"L1"}) {
			t.Fatal(j)
		}
		if j, _ := r.Junctor("either"); (j.Status == Independent) != (truth == argument.TruthTrue) {
			t.Fatal(j)
		}
	}
	d.Junctors = d.Junctors[1:2]
	r, err := Evaluate(d)
	if err != nil {
		t.Fatal(err)
	}
	assertStatementTruth(t, r, "L1", argument.TruthUnknown, TruthDerived)
	if j, _ := r.Junctor("self"); j.Status != Unsupported {
		t.Fatal(j)
	}
}
