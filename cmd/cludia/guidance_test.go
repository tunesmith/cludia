// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestGuidanceJSONContractIsUseCaseNeutral(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"guidance", "--json"}, &stdout, &stderr); err != nil {
		t.Fatalf("guidance: %v", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	assertExactKeys(t, raw, "schema_version", "use_case_neutral", "statement_authoring", "statement_composition", "inference_authoring", "facts_and_values", "truth_evaluation", "defeat_authoring", "workspace_maintenance", "statement_identity", "text_edits", "slugs", "scripted_authoring", "deletion", "material_replacement", "renumbering")
	var output guidanceOutput
	if err := json.Unmarshal(stdout.Bytes(), &output); err != nil {
		t.Fatal(err)
	}
	if !output.UseCaseNeutral || !output.StatementIdentity.IDRequired || !output.StatementIdentity.MateriallyDifferentGetsNewID || output.StatementIdentity.SemanticEquivalenceMechanical || !output.StatementIdentity.RolePrefixesCurrent || !output.StatementIdentity.PremisePromotionChangesID || !output.StatementIdentity.PremisePromotionExternalWarning || len(output.StatementIdentity.PremisePromotionMappingFields) != 2 || output.StatementIdentity.PremisePromotionMappingFields[0] != "previous_id" || output.StatementIdentity.PremisePromotionMappingFields[1] != "current_id" {
		t.Fatalf("identity guidance = %#v", output)
	}
	if !output.StatementAuthoring.TruthAptRequired || output.StatementAuthoring.QuestionsSupported || output.StatementAuthoring.QuestionAlternative != "conversation or adjacent notes" || output.StatementAuthoring.HypothesesAsUnknownPropositions || output.StatementAuthoring.UnknownTruthFlag != "--truth U" || output.StatementAuthoring.DefaultTruth != "T" || output.StatementAuthoring.AuthoredTrueMeans != "accepted, not verified" || !output.StatementAuthoring.VerificationRecordSeparate || output.StatementAuthoring.ConfidenceSupported {
		t.Fatalf("statement authoring guidance = %#v", output.StatementAuthoring)
	}
	if composition := output.StatementComposition; !composition.SubjectNotWorkspace || composition.WorkspaceIDsInText || composition.DiscoveryHistoryInText || !composition.OneClaimPerStatement || !composition.OneClaimAppliesToPremises || !composition.DatedEventSequenceException || composition.DerivedTextRestatesReasons || composition.UnneededExamples || !composition.SelfContained || !composition.TimeBoundClaimsDated || !composition.PreferUpkeepFreeWording || composition.CurrentStatePrefix != "As of <date>" || !composition.RedateWhenRechecked {
		t.Fatalf("statement composition guidance = %#v", composition)
	}
	if inference := output.InferenceAuthoring; !inference.SourcesSufficient || !inference.EverySourceNecessary || inference.CorroborationIsSource || !inference.MissingLinkAsPremise || inference.GeneralRuleFromFewCases || inference.ShareWhenExistenceSuffices || inference.PreferredMaxSources != 3 || inference.ManySourcesWarning != "concludia_junctor_sources_many" || !inference.GroupIntoIntermediateLemma {
		t.Fatalf("inference authoring guidance = %#v", inference)
	}
	if values := output.FactsAndValues; len(values.ValueKindFor) != 2 || values.ObservedKind != "fact" || values.OtherPartyPositionKind != "fact" || len(values.OtherPartyPositionStates) != 3 || values.ReportAsClaim || !values.DeriveNarrowValues || !values.UnderivedValuesFewAndGeneral || !values.PlanOrChoiceValueNeedsArgument || values.NegativeStrategies {
		t.Fatalf("facts and values guidance = %#v", values)
	}
	if !output.TruthEvaluation.AuthoredTruthLeafOnly || !output.TruthEvaluation.EffectiveCalculated || output.TruthEvaluation.EffectivePersisted || output.TruthEvaluation.EvaluationVersion != 1 || output.TruthEvaluation.Mode != "grounded" || !output.TruthEvaluation.DefeatsIncluded || output.TruthEvaluation.EvaluateCommand != "evaluate" || output.TruthEvaluation.NormalizeCommand != "normalize-truth" {
		t.Fatalf("truth evaluation guidance = %#v", output.TruthEvaluation)
	}
	if !output.DefeatAuthoring.ChangesEffectiveTruth || !output.DefeatAuthoring.GroundedAcceptanceApplies || output.DefeatAuthoring.CaveatAutomaticallyDefeats || output.DefeatAuthoring.UndermineWhen == "" || output.DefeatAuthoring.UndercutWhen == "" || output.DefeatAuthoring.CounterpointWhen == "" || len(output.DefeatAuthoring.NonDefeatExamples) != 3 || len(output.DefeatAuthoring.NonDefeatAlternatives) != 3 || output.DefeatAuthoring.InspectionCommand != "evaluate" {
		t.Fatalf("defeat authoring guidance = %#v", output.DefeatAuthoring)
	}
	if maintenance := output.WorkspaceMaintenance; !maintenance.ArgumentNotStatusTracker || maintenance.KeepWhen == "" || maintenance.HistoryReasonToKeep || len(maintenance.SupersedeSteps) != 4 || maintenance.ContradictingStatementsStand || maintenance.CorrectionAttachedToWrong || !maintenance.SharedChangesDeliberate || maintenance.RestoreFromMemory || !maintenance.ChecksAtEachWrite || len(maintenance.WriteCommands) != 5 {
		t.Fatalf("workspace maintenance guidance = %#v", maintenance)
	}
	if !output.TextEdits.SamePropositionRequired || output.TextEdits.Flag != "--same-proposition" || output.TextEdits.TruthKindRequireFlag {
		t.Fatalf("edit guidance = %#v", output.TextEdits)
	}
	if !output.Slugs.Optional || !output.Slugs.Mutable || output.Slugs.OldAliasesRetained || !output.Slugs.RelationsUseIDs {
		t.Fatalf("slug guidance = %#v", output.Slugs)
	}
	if output.ScriptedAuthoring.PredictGeneratedIDs || output.ScriptedAuthoring.ExplicitIDFlag != "--id" || !output.ScriptedAuthoring.ExplicitIDMustEqualNext || output.ScriptedAuthoring.CustomIDsAuthored || output.ScriptedAuthoring.NextIDsMetadata != "cludia-next-ids" || output.ScriptedAuthoring.AddResultIDField != "statement.id" || !output.ScriptedAuthoring.SuccessfulMutationResultAuthoritative || output.ScriptedAuthoring.AtomicBatchCommand != "add-batch" || output.ScriptedAuthoring.BatchInputSchemaVersion != 2 || output.ScriptedAuthoring.BatchResultMappingField != "statements, derivations, and defeats" || !output.ScriptedAuthoring.BatchDryRunMappingTentative {
		t.Fatalf("scripted authoring guidance = %#v", output.ScriptedAuthoring)
	}
	if !output.Deletion.DryRunAvailable || output.Deletion.DryRunFlag != "--dry-run" || !output.Deletion.RemoveAttachedCounterpointsFirst || output.Deletion.CounterpointRemovalCommand != "remove-counterpoint" {
		t.Fatalf("deletion guidance = %#v", output.Deletion)
	}
	if output.MaterialReplacement.EditCommandAppropriate || output.MaterialReplacement.Command != "replace" || !output.MaterialReplacement.TwoPhase || !output.MaterialReplacement.DryRunRequired || !output.MaterialReplacement.ApplyTokenRequired || !output.MaterialReplacement.RelationChoicesExplicit || !output.MaterialReplacement.OldRetainedByDefault || output.MaterialReplacement.AutomaticRetargetAll {
		t.Fatalf("replacement guidance = %#v", output.MaterialReplacement)
	}
	if output.Renumbering.Command != "renumber" || !output.Renumbering.OrdinaryAllocationMonotonic || output.Renumbering.DeletedIDsReusedOrdinarily || !output.Renumbering.SoleNumberingReset || !output.Renumbering.TwoPhase || !output.Renumbering.ApplyTokenRequired || !output.Renumbering.CompleteMapping || !output.Renumbering.ExternalScopeWarning || output.Renumbering.TUIHotkey {
		t.Fatalf("renumbering guidance = %#v", output.Renumbering)
	}
}

func TestGuidanceHumanOutputExplainsTruthAptBoundary(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"guidance"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"accepted facts and values", "Disconnected premises", "speculative hypotheses", "genuinely uncertain", "--truth U", "does not author confidence scores", "leaf premises and leaf counterpoints", "⊢/◇/⊬", "not prove the proposition false", "grounded three-valued", "normalize-truth", "case-specific record information", "Bare possibility", "not automatically a defeat", "sources do not suffice", "repair or narrow the exact inference"} {
		if !bytes.Contains(stdout.Bytes(), []byte(want)) {
			t.Fatalf("guidance missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestGuidanceHumanOutputStatesAuthoringDiscipline(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"guidance"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Statement composition contract:", "never about the workspace", "no workspace IDs or slugs", "not how it came to be known", "lemma posing as a premise", "dated sequence of events", "states only what follows", "stands on its own", "As of <date>",
		"Inference authoring contract:", "if every source is true, the target must be true", "Corroborating evidence", "A general rule does not follow from a few cases", "existence of a case suffices", "concludia_junctor_sources_many",
		"Fact and value contract:", "--kind value", "with whose it is and its date", "State the claim, not the report", "deeper value plus facts", "carries no force toward a conclusion",
		"accepted, not that it was verified",
		"Workspace maintenance contract:", "not a status tracker", "History is not a reason", "Supersede, never contradict", "with a correction attached", "do not restore it from memory", "immediately before each add",
	} {
		if !bytes.Contains(stdout.Bytes(), []byte(want)) {
			t.Fatalf("guidance missing %q:\n%s", want, stdout.String())
		}
	}
	if !bytes.HasSuffix(stdout.Bytes(), []byte("These rules do not assume any particular workspace organization or use case.\n")) {
		t.Fatalf("guidance must end with the use-case-neutral statement:\n%s", stdout.String())
	}
}
