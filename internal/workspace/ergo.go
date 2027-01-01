// SPDX-FileCopyrightText: 2027 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package workspace

import (
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"

	"github.com/tunesmith/cludia/internal/argfile"
	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/diagnostic"
	"github.com/tunesmith/cludia/internal/validation"
)

type ErgoPlan struct {
	Before, After *argument.Document
	Result        argument.ErgoResult
	Token         string
	Profile       validation.Profile
	Diagnostics   []diagnostic.Diagnostic
}

// ConvertErgo previews when token is empty. Bind both the exact input bytes
// (including trivia) and the proposed serialization to the reviewed plan.
func ConvertErgo(path, token string) (ErgoPlan, error) {
	plan := ErgoPlan{Profile: validation.ProfileConcludia}
	data, err := os.ReadFile(path)
	if err != nil {
		return plan, &argument.MutationError{Code: "file_read", Message: err.Error()}
	}
	plan.Before, plan.Profile, plan.Diagnostics = validateParsed(argfile.Parse(string(data)), "")
	if diagnostic.HasErrors(plan.Diagnostics) {
		return plan, nil
	}
	plan.After, plan.Result, err = argument.ConvertErgo(plan.Before)
	if err != nil {
		return plan, err
	}
	// A bijective relabeling preserves all retained support loops (ADR 0017).
	validated := validation.ValidateEdit(plan.After, plan.After, plan.Profile)
	if !validated.OK() {
		plan.Diagnostics = validated.Diagnostics
		return plan, nil
	}
	serialized, err := argfile.Serialize(plan.After)
	if err != nil {
		return plan, &argument.MutationError{Code: "ergo_serialization_failed", Message: err.Error()}
	}
	// Verify the exact text that will be written, including prose and scoped
	// references. LegacyWorkspaceProfile only describes the input spelling.
	saved := argfile.Parse(serialized)
	expected := *plan.After
	expected.LegacyWorkspaceProfile = false
	if diagnostic.HasErrors(saved.Diagnostics) || !reflect.DeepEqual(saved.Document, &expected) {
		return plan, &argument.MutationError{Code: "ergo_serialization_failed", Message: "conversion would not round-trip losslessly"}
	}
	h := sha256.New()
	fmt.Fprintf(h, "convert-ergo-v1:%d:", len(data))
	h.Write(data)
	h.Write([]byte(serialized))
	plan.Token = fmt.Sprintf("%x", h.Sum(nil))
	if token != "" {
		if token != plan.Token {
			return plan, argfile.ErrFileChanged
		}
		if plan.Result.Changed {
			if err := argfile.SaveAtomicIfUnchanged(path, plan.After, data); err != nil {
				if err == argfile.ErrFileChanged {
					return plan, err
				}
				return plan, &argument.MutationError{Code: "ergo_save_failed", Message: err.Error(), Element: plan.Before.ID}
			}
		}
	}
	return plan, nil
}
