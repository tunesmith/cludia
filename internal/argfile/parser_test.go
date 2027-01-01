// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package argfile

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/diagnostic"
)

func TestWorkspaceExampleParsesAndSemanticallyRoundTrips(t *testing.T) {
	parsed := ParseFile(filepath.Join("..", "..", "examples", "broken-window-workspace.arg"))
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	if got := len(parsed.Document.Statements); got != 9 {
		t.Fatalf("statements = %d, want 9", got)
	}
	if got := len(parsed.Document.Junctors); got != 2 {
		t.Fatalf("junctors = %d, want 2", got)
	}
	if got := len(parsed.Document.Defeats); got != 4 {
		t.Fatalf("defeats = %d, want 4", got)
	}
	if parsed.Document.Junctors[0].ID != "J1" || parsed.Document.Junctors[1].ID != "J2" {
		t.Fatalf("junctor labels not preserved: %#v", parsed.Document.Junctors)
	}

	serialized, err := Serialize(parsed.Document)
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	roundTrip := Parse(serialized)
	if diagnostic.HasErrors(roundTrip.Diagnostics) {
		t.Fatalf("round-trip diagnostics: %#v\n%s", roundTrip.Diagnostics, serialized)
	}
	if !reflect.DeepEqual(parsed.Document, roundTrip.Document) {
		t.Fatalf("semantic round trip changed document\nbefore: %#v\nafter:  %#v\n%s", parsed.Document, roundTrip.Document, serialized)
	}
}

func TestConcludiaConstructsRoundTrip(t *testing.T) {
	input := `argument compatibility "Compatibility"
meta author="test", version="0.1.0", custom="preserved"

premise[fact] P1:first ::T "First"
premise[fact] P2:second ::F "Second"

lemma[fact] L1:either "Either source"
  <- OR#alternatives(P1, P2)

conclusion[value] C1:result "Result"
  <- AND(L1)

undermine CP1:challenge ::T "P1 is challenged" -> premise P1
rejoinder CP2:reply ::T "Reply" -> counterpoint CP1
undercut CP3:link-challenge ::T "The OR link is challenged" -> inference alternatives:target L1
`
	parsed := Parse(input)
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	if parsed.Document.Junctors[0].Connector != argument.ConnectorOR || parsed.Document.Junctors[0].ID != "alternatives" {
		t.Fatalf("OR junctor not preserved: %#v", parsed.Document.Junctors[0])
	}
	if len(parsed.Document.Junctors) != 2 || parsed.Document.Junctors[1].ID != "J1" || parsed.Document.Junctors[1].Sources[0] != "L1" {
		t.Fatalf("single-source inference not preserved: %#v", parsed.Document.Junctors)
	}
	serialized, err := Serialize(parsed.Document)
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	roundTrip := Parse(serialized)
	if diagnostic.HasErrors(roundTrip.Diagnostics) {
		t.Fatalf("round-trip diagnostics: %#v\n%s", roundTrip.Diagnostics, serialized)
	}
	if !reflect.DeepEqual(parsed.Document, roundTrip.Document) {
		t.Fatalf("round trip changed compatibility document\nbefore: %#v\nafter: %#v", parsed.Document, roundTrip.Document)
	}
}

func TestCurrentConcludiaFixtureParsesValidatesAndRoundTrips(t *testing.T) {
	parsed := ParseFile(filepath.Join("testdata", "concludia-auto-backups.arg"))
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	serialized, err := Serialize(parsed.Document)
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	roundTrip := Parse(serialized)
	if diagnostic.HasErrors(roundTrip.Diagnostics) {
		t.Fatalf("round-trip diagnostics: %#v", roundTrip.Diagnostics)
	}
	if !reflect.DeepEqual(parsed.Document, roundTrip.Document) {
		t.Fatal("current Concludia fixture changed on semantic round trip")
	}
}

func TestMultilineStatementsAreDedented(t *testing.T) {
	input := "argument multi \"Multiline\"\n\n" +
		"premise[fact] P1:first ::T \"\"\"\n" +
		"    First line\n" +
		"      indented detail\n" +
		"    \"\"\"\n"
	parsed := Parse(input)
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	if got, want := parsed.Document.Statements[0].Text, "First line\n  indented detail"; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestUnknownSyntaxIsDiagnosedInsteadOfDropped(t *testing.T) {
	parsed := Parse("argument bad \"Bad\"\nmeta known=\"yes\", not-valid\npremise P1 ::T \"One\"\nunknown construct\n")
	assertDiagnosticCode(t, parsed.Diagnostics, "metadata_invalid")
	assertDiagnosticCode(t, parsed.Diagnostics, "statement_invalid")
}

func TestMetadataEntriesRequireCommas(t *testing.T) {
	parsed := Parse("argument bad \"Bad\"\nmeta first=\"one\" second=\"two\"\npremise P1 ::T \"One\"\n")
	assertDiagnosticCode(t, parsed.Diagnostics, "metadata_invalid")
}

func TestGeneratedJunctorIDDoesNotCollideWithStatementID(t *testing.T) {
	parsed := Parse("argument ids \"IDs\"\npremise J1 ::T \"Reserved\"\npremise P1 ::T \"One\"\nlemma L1 \"Result\"\n  <- AND(J1, P1)\n")
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	if got := parsed.Document.Junctors[0].ID; got != "J2" {
		t.Fatalf("generated junctor id = %q, want J2", got)
	}
}

func TestStatementReferenceResolutionGivesExactIDPrecedenceOverSlug(t *testing.T) {
	parsed := Parse("argument refs \"References\"\npremise first:claim ::T \"Slug owner\"\npremise claim:exact ::T \"ID owner\"\nlemma result \"Result\"\n  <- AND(claim, first)\n")
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatalf("parse diagnostics: %#v", parsed.Diagnostics)
	}
	if got := parsed.Document.Junctors[0].Sources; !reflect.DeepEqual(got, []string{"claim", "first"}) {
		t.Fatalf("resolved sources = %#v", got)
	}
}

func assertDiagnosticCode(t *testing.T, diagnostics []diagnostic.Diagnostic, code string) {
	t.Helper()
	for _, item := range diagnostics {
		if item.Code == code {
			return
		}
	}
	t.Fatalf("diagnostic %q not found in %#v", code, diagnostics)
}

func TestInferenceReferencesSurviveCanonicalLabels(t *testing.T) {
	const header = `argument ids "IDs"
premise P1 ::T "One"
premise P2 ::T "Two"
conclusion C1 "Result"
  <- `
	for _, tc := range []struct {
		clauses, ref, want string
		ambiguous          bool
	}{
		{"AND(P1); AND(P1)", "J2", "J2", false},
		{"AND#J7(P1); AND#J1(P1)", "J1", "J1", false},
		{"AND#basis(P1); AND#J7(P1)", "J1", "basis", false},
		{"AND#J7(P1); AND(P1)", "J2", "J8", false},
		{"AND#J7(P1); AND(P1,P2)", "J1", "J7", false},
		{"AND(P1); AND(P1,P2)", "J1", "J1", true},
		{"AND(P1); AND(P1,P2)", "J2", "J1", false},
	} {
		t.Run(tc.clauses+"/"+tc.ref, func(t *testing.T) {
			parsed := Parse(header + tc.clauses + "\n" + `undercut CP1 ::T "Objection" -> inference ` + tc.ref + ":target C1")
			if diagnostic.HasErrors(parsed.Diagnostics) || len(parsed.Document.Junctors) != 2 || parsed.Document.Defeats[0].JunctorID != tc.want {
				t.Fatalf("got %#v, diagnostics %#v", parsed.Document, parsed.Diagnostics)
			}
			if tc.ambiguous {
				assertDiagnosticCode(t, parsed.Diagnostics, "inference_reference_ambiguous")
				if len(parsed.Document.Junctors[1].Sources) != 2 || parsed.Document.Junctors[1].ID != "J1" {
					t.Fatal("legacy undercut moved")
				}
			} else if len(parsed.Diagnostics) > 0 {
				t.Fatal(parsed.Diagnostics)
			}
			data, err := Serialize(parsed.Document)
			if err != nil {
				t.Fatal(err)
			}
			again := Parse(data)
			if len(again.Diagnostics) != 0 || !reflect.DeepEqual(again.Document, parsed.Document) {
				t.Fatalf("unstable undercut: %s", data)
			}
		})
	}
}

func TestAnonymousSingleRespectsReservationsAndLegacyInferenceTarget(t *testing.T) {
	parsed := Parse(`argument ids "IDs"
meta profile="cludia", cludia-next-ids="v1;P=3;L=2;C=2;CP=2;J=20"
premise J1 ::T "Reserved"
premise P1 ::T "One"
premise P2 ::T "Two"
lemma L1 "Partial"
  <- AND(P1)
conclusion C1 "Result"
  <- AND(L1,P2); OR#J2(J1,P1)
undercut CP1 ::T "Objection" -> inference J3:target C1`)
	if diagnostic.HasErrors(parsed.Diagnostics) {
		t.Fatal(parsed.Diagnostics)
	}
	assertDiagnosticCode(t, parsed.Diagnostics, "inference_reference_ambiguous")
	doc := parsed.Document
	if doc.Junctors[0].ID != "J20" || doc.Junctors[1].ID != "J3" || doc.Junctors[2].ID != "J2" || doc.Defeats[0].JunctorID != "J3" {
		t.Fatal(doc)
	}
}

func TestErgoLabelsPreserveLegacyAnonymousReferences(t *testing.T) {
	const header = `argument mixed "Mixed"
premise P1 ::T "First"
premise P2 ::T "Second"
conclusion C1 "Result"
  <- `
	const objection = "\nundercut CP1 ::T \"Exception\" -> inference "
	for _, tc := range []struct{ clauses, ref, want, warning string }{
		{"AND(P1); AND#E42(P1,P2)", "J1", "J1", ""},
		{"AND(P1); AND(P1,P2); OR#E7(P1,P2)", "J1", "J1", "inference_reference_ambiguous"},
		{"AND#E7(P1); AND#J1(P1)", "J1", "J1", ""},
		{"AND#E7(P1); AND#backup(P1)", "J1", "E7", ""},
		{"AND#E7(P1); AND#backup(P1)", "backup", "backup", ""},
	} {
		parsed := Parse(header + tc.clauses + objection + tc.ref + ":target C1")
		if diagnostic.HasErrors(parsed.Diagnostics) || parsed.Document.Defeats[0].JunctorID != tc.want {
			t.Fatal(tc, parsed.Diagnostics, parsed.Document)
		}
		if tc.warning != "" {
			assertDiagnosticCode(t, parsed.Diagnostics, tc.warning)
		}
		saved, err := Serialize(parsed.Document)
		if err != nil || !reflect.DeepEqual(Parse(saved).Document, parsed.Document) {
			t.Fatal(tc, err, saved)
		}
	}
	for input, code := range map[string]string{
		"AND#E7(P1); AND#E7(P2)":                  "junctor_id_duplicate",
		"AND#E7(P1)" + objection + "J7:target C1": "defeat_junctor_unknown",
		"AND#J7(P1)" + objection + "E7:target C1": "defeat_junctor_unknown",
	} {
		assertDiagnosticCode(t, Parse(header+input).Diagnostics, code)
	}
}

func TestAnonymousSingleWithSparseErgoCounter(t *testing.T) {
	parsed := Parse(`argument test "Test"
meta profile="cludia", cludia-next-ids="v1;P=3;L=1;C=2;CP=2;E=50"
premise P1 ::T "One"
premise P2 ::T "Two"
conclusion C1 "Result"
  <- AND(P1); OR(P1,P2); AND#E7(P2)
undercut CP1 ::T "Exception" -> inference E50:target C1`)
	doc := parsed.Document
	if diagnostic.HasErrors(parsed.Diagnostics) || doc.Junctors[0].ID != "E50" || doc.Junctors[1].ID != "J1" || doc.Defeats[0].JunctorID != "E50" || argument.NextJunctorID(doc) != "E51" {
		t.Fatal(parsed.Diagnostics, doc)
	}
}
