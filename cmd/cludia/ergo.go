// SPDX-FileCopyrightText: 2027 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/tunesmith/cludia/internal/argfile"
	"github.com/tunesmith/cludia/internal/diagnostic"
	"github.com/tunesmith/cludia/internal/validation"
	"github.com/tunesmith/cludia/internal/workspace"
)

type ergoOutput struct {
	SchemaVersion int                     `json:"schema_version"`
	Action        string                  `json:"action"`
	DryRun        bool                    `json:"dry_run"`
	Changed       bool                    `json:"changed"`
	Profile       validation.Profile      `json:"profile"`
	Document      documentOutput          `json:"document"`
	Proposed      map[string]string       `json:"proposed_renames"`
	Renames       map[string]string       `json:"inferenceRenames"`
	Before        string                  `json:"next_ids_before"`
	After         string                  `json:"next_ids_after"`
	PlanToken     string                  `json:"plan_token"`
	Changes       []changeOutput          `json:"changes"`
	Diagnostics   []diagnostic.Diagnostic `json:"diagnostics"`
}

func runConvertErgo(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("convert-ergo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "output versioned JSON")
	dryRun := fs.Bool("dry-run", false, "preview the conversion")
	applyToken := fs.String("apply-token", "", "apply the reviewed conversion")
	fs.Usage = func() { writeConvertErgoUsage(fs.Output()) }
	if err := fs.Parse(flagsFirst(args, map[string]bool{"apply-token": true})); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	token := strings.TrimSpace(*applyToken)
	if fs.NArg() != 1 || *dryRun == (token != "") {
		fs.Usage()
		return fmt.Errorf("convert-ergo expects one file and exactly one of --dry-run or --apply-token")
	}
	plan, err := workspace.ConvertErgo(fs.Arg(0), token)
	if errors.Is(err, argfile.ErrFileChanged) {
		return writeMutationFailure(stdout, *jsonOutput, plan.Profile, "ergo_plan_stale", "workspace or conversion changed; run --dry-run again", plan.Before.ID)
	}
	if err != nil {
		return writeArgumentMutationFailure(stdout, *jsonOutput, plan.Profile, err)
	}
	if diagnostic.HasErrors(plan.Diagnostics) {
		if err := writeFailure(stdout, *jsonOutput, plan.Profile, plan.Diagnostics); err != nil {
			return err
		}
		return errValidationFailed
	}
	result := plan.Result
	out := ergoOutput{
		SchemaVersion: outputSchemaVersion, Action: "convert-ergo", DryRun: *dryRun,
		Changed: result.Changed, Profile: plan.Profile, Document: documentSummary(plan.After),
		Proposed: result.Proposed, Renames: result.Renames, Before: result.Before.MetadataValue(), After: result.After.MetadataValue(),
		PlanToken: plan.Token, Changes: []changeOutput{}, Diagnostics: plan.Diagnostics,
	}
	for _, j := range plan.Before.Junctors {
		if id, ok := result.Proposed[j.ID]; ok {
			out.Changes = append(out.Changes, changeOutput{Operation: "renamed", ElementType: "junctor", ID: id})
		}
	}
	for i, d := range plan.After.Defeats {
		if d != plan.Before.Defeats[i] {
			out.Changes = append(out.Changes, changeOutput{Operation: "updated", ElementType: "defeat", ID: d.From})
		}
	}
	if result.Changed {
		out.Changes = appendMetadataChange(out.Changes, nextIDsMetadataChange(plan.Before, plan.After))
		out.Changes = appendProfileMigrationChange(out.Changes, plan.Before)
	}
	if len(result.Proposed) > 0 {
		out.Diagnostics = append(out.Diagnostics, diagnostic.Diagnostic{Code: "external_id_references_unchecked", Severity: diagnostic.SeverityWarning, Element: plan.Before.ID, Message: "Review external references. Authored text and other files are unchanged."})
	}
	if len(result.Proposed) > 0 && len(result.Proposed) == len(result.Renames) {
		out.Diagnostics = append(out.Diagnostics, diagnostic.Diagnostic{
			Code: "ergo_history_requires_v2", Severity: diagnostic.SeverityWarning, Element: plan.Before.ID,
			Message: "Conversion history requires a Cludia build supporting v2 counters. Cludia 1.6.0 cannot open this workspace.",
		})
	}
	if *jsonOutput {
		return writeIndentedJSON(stdout, out)
	}
	for _, from := range slices.Sorted(maps.Keys(out.Renames)) {
		status := "retained"
		if _, ok := out.Proposed[from]; ok {
			status = "converted"
			if out.DryRun {
				status = "proposed"
			}
		}
		fmt.Fprintf(stdout, "%s -> %s (%s)\n", from, out.Renames[from], status)
	}
	before, _, _ := strings.Cut(out.Before, ";renames=")
	after, _, _ := strings.Cut(out.After, ";renames=")
	fmt.Fprintf(stdout, "Next IDs: %s -> %s\n", before, after)
	for _, item := range out.Diagnostics {
		writeDiagnostic(stdout, item)
	}
	if !out.Changed {
		fmt.Fprintln(stdout, "No conversion needed.")
	}
	if out.DryRun {
		fmt.Fprintf(stdout, "plan token: %s\ndry-run: no file changes written\n", out.PlanToken)
	} else if out.Changed {
		fmt.Fprintln(stdout, "Converted to Ergo.")
	}
	return nil
}

func writeConvertErgoUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: cludia convert-ergo [--json] FILE (--dry-run | --apply-token TOKEN)")
	fmt.Fprintln(w, "Convert numbered J inferences to E (Ergo) without compacting IDs. Review the mapping before applying.")
}
