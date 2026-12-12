// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

type guidanceOutput struct {
	SchemaVersion        int                          `json:"schema_version"`
	UseCaseNeutral       bool                         `json:"use_case_neutral"`
	StatementAuthoring   statementAuthoringGuidance   `json:"statement_authoring"`
	StatementComposition statementCompositionGuidance `json:"statement_composition"`
	InferenceAuthoring   inferenceAuthoringGuidance   `json:"inference_authoring"`
	FactsAndValues       factsAndValuesGuidance       `json:"facts_and_values"`
	TruthEvaluation      truthEvaluationGuidance      `json:"truth_evaluation"`
	DefeatAuthoring      defeatAuthoringGuidance      `json:"defeat_authoring"`
	WorkspaceMaintenance workspaceMaintenanceGuidance `json:"workspace_maintenance"`
	StatementIdentity    statementIdentityGuidance    `json:"statement_identity"`
	TextEdits            textEditGuidance             `json:"text_edits"`
	Slugs                slugGuidance                 `json:"slugs"`
	ScriptedAuthoring    scriptedAuthoringGuidance    `json:"scripted_authoring"`
	Deletion             deletionGuidance             `json:"deletion"`
	MaterialReplacement  materialReplacementGuidance  `json:"material_replacement"`
	Renumbering          renumberingGuidance          `json:"renumbering"`
}

type truthEvaluationGuidance struct {
	AuthoredTruthLeafOnly bool     `json:"authored_truth_leaf_only"`
	ManualRoles           []string `json:"manual_roles"`
	EffectiveCalculated   bool     `json:"effective_truth_calculated"`
	EffectivePersisted    bool     `json:"effective_truth_persisted"`
	EvaluationVersion     int      `json:"evaluation_version"`
	Mode                  string   `json:"mode"`
	DefeatsIncluded       bool     `json:"defeats_included"`
	EvaluateCommand       string   `json:"evaluate_command"`
	NormalizeCommand      string   `json:"normalize_command"`
}

type statementAuthoringGuidance struct {
	TruthAptRequired                bool   `json:"truth_apt_required"`
	QuestionsSupported              bool   `json:"questions_supported"`
	QuestionAlternative             string `json:"question_alternative"`
	HypothesesAsUnknownPropositions bool   `json:"hypotheses_as_unknown_propositions"`
	UnknownTruthFlag                string `json:"unknown_truth_flag"`
	DefaultTruth                    string `json:"default_truth"`
	AuthoredTrueMeans               string `json:"authored_true_means"`
	VerificationRecordSeparate      bool   `json:"verification_record_separate"`
	ConfidenceSupported             bool   `json:"confidence_supported"`
}

type statementCompositionGuidance struct {
	SubjectNotWorkspace         bool   `json:"subject_not_workspace"`
	WorkspaceIDsInText          bool   `json:"workspace_ids_in_text"`
	DiscoveryHistoryInText      bool   `json:"discovery_history_in_text"`
	OneClaimPerStatement        bool   `json:"one_claim_per_statement"`
	OneClaimAppliesToPremises   bool   `json:"one_claim_applies_to_premises"`
	DatedEventSequenceException bool   `json:"dated_event_sequence_exception"`
	DerivedTextRestatesReasons  bool   `json:"derived_text_restates_reasons"`
	UnneededExamples            bool   `json:"unneeded_examples"`
	SelfContained               bool   `json:"self_contained"`
	TimeBoundClaimsDated        bool   `json:"time_bound_claims_dated"`
	PreferUpkeepFreeWording     bool   `json:"prefer_upkeep_free_wording"`
	CurrentStatePrefix          string `json:"current_state_prefix"`
	RedateWhenRechecked         bool   `json:"redate_when_rechecked"`
}

type inferenceAuthoringGuidance struct {
	SourcesSufficient          bool   `json:"sources_sufficient"`
	EverySourceNecessary       bool   `json:"every_source_necessary"`
	CorroborationIsSource      bool   `json:"corroboration_is_source"`
	MissingLinkAsPremise       bool   `json:"missing_link_as_premise"`
	GeneralRuleFromFewCases    bool   `json:"general_rule_from_few_cases"`
	ShareWhenExistenceSuffices bool   `json:"share_when_existence_suffices"`
	PreferredMaxSources        int    `json:"preferred_max_sources"`
	ManySourcesWarning         string `json:"many_sources_warning"`
	GroupIntoIntermediateLemma bool   `json:"group_into_intermediate_lemma"`
}

type factsAndValuesGuidance struct {
	ValueKindFor                   []string `json:"value_kind_for"`
	ObservedKind                   string   `json:"observed_kind"`
	OtherPartyPositionKind         string   `json:"other_party_position_kind"`
	OtherPartyPositionStates       []string `json:"other_party_position_states"`
	ReportAsClaim                  bool     `json:"report_as_claim"`
	DeriveNarrowValues             bool     `json:"derive_narrow_values"`
	UnderivedValuesFewAndGeneral   bool     `json:"underived_values_few_and_general"`
	PlanOrChoiceValueNeedsArgument bool     `json:"plan_or_choice_value_needs_argument"`
	NegativeStrategies             bool     `json:"negative_strategies"`
}

type workspaceMaintenanceGuidance struct {
	ArgumentNotStatusTracker     bool     `json:"argument_not_status_tracker"`
	KeepWhen                     string   `json:"keep_when"`
	HistoryReasonToKeep          bool     `json:"history_reason_to_keep"`
	SupersedeSteps               []string `json:"supersede_steps"`
	ContradictingStatementsStand bool     `json:"contradicting_statements_stand"`
	CorrectionAttachedToWrong    bool     `json:"correction_attached_to_wrong"`
	SharedChangesDeliberate      bool     `json:"shared_changes_deliberate"`
	RestoreFromMemory            bool     `json:"restore_from_memory"`
	ChecksAtEachWrite            bool     `json:"checks_at_each_write"`
	WriteCommands                []string `json:"write_commands"`
}

type defeatAuthoringGuidance struct {
	ChangesEffectiveTruth      bool     `json:"changes_effective_truth"`
	GroundedAcceptanceApplies  bool     `json:"grounded_acceptance_applies"`
	UndermineWhen              string   `json:"undermine_when"`
	UndercutWhen               string   `json:"undercut_when"`
	CounterpointWhen           string   `json:"counterpoint_when"`
	CaveatAutomaticallyDefeats bool     `json:"caveat_automatically_defeats"`
	NonDefeatExamples          []string `json:"non_defeat_examples"`
	NonDefeatAlternatives      []string `json:"non_defeat_alternatives"`
	InspectionCommand          string   `json:"inspection_command"`
}

type statementIdentityGuidance struct {
	IDRequired                      bool     `json:"id_required"`
	IDMeaning                       string   `json:"id_meaning"`
	MateriallyDifferentGetsNewID    bool     `json:"materially_different_gets_new_id"`
	SemanticEquivalenceMechanical   bool     `json:"semantic_equivalence_mechanical"`
	RolePrefixesCurrent             bool     `json:"role_prefixes_current"`
	PremisePromotionChangesID       bool     `json:"premise_promotion_changes_id"`
	PremisePromotionMappingFields   []string `json:"premise_promotion_mapping_fields"`
	PremisePromotionExternalWarning bool     `json:"premise_promotion_external_warning"`
}

type textEditGuidance struct {
	SamePropositionRequired bool   `json:"same_proposition_required"`
	Flag                    string `json:"flag"`
	TruthKindRequireFlag    bool   `json:"truth_kind_require_flag"`
}

type slugGuidance struct {
	Optional             bool     `json:"optional"`
	Mutable              bool     `json:"mutable"`
	OldAliasesRetained   bool     `json:"old_aliases_retained"`
	RelationsUseIDs      bool     `json:"relations_use_ids"`
	Operations           []string `json:"operations"`
	ExternalScopeWarning bool     `json:"external_scope_warning"`
}

type scriptedAuthoringGuidance struct {
	PredictGeneratedIDs                   bool   `json:"predict_generated_ids"`
	ExplicitIDFlag                        string `json:"explicit_id_flag"`
	ExplicitIDMustEqualNext               bool   `json:"explicit_id_must_equal_next"`
	CustomIDsAuthored                     bool   `json:"custom_ids_authored"`
	NextIDsMetadata                       string `json:"next_ids_metadata"`
	AddResultIDField                      string `json:"add_result_id_field"`
	SuccessfulMutationResultAuthoritative bool   `json:"successful_mutation_result_authoritative"`
	AtomicBatchCommand                    string `json:"atomic_batch_command"`
	BatchInputSchemaVersion               int    `json:"batch_input_schema_version"`
	BatchResultMappingField               string `json:"batch_result_mapping_field"`
	BatchDryRunMappingTentative           bool   `json:"batch_dry_run_mapping_tentative"`
}

type deletionGuidance struct {
	DryRunAvailable                  bool   `json:"dry_run_available"`
	DryRunFlag                       string `json:"dry_run_flag"`
	RemoveAttachedCounterpointsFirst bool   `json:"remove_attached_counterpoints_first"`
	CounterpointRemovalCommand       string `json:"counterpoint_removal_command"`
}

type materialReplacementGuidance struct {
	EditCommandAppropriate  bool     `json:"edit_command_appropriate"`
	CurrentPrimitiveSteps   []string `json:"current_primitive_steps"`
	Command                 string   `json:"command"`
	TwoPhase                bool     `json:"two_phase"`
	DryRunRequired          bool     `json:"dry_run_required"`
	ApplyTokenRequired      bool     `json:"apply_token_required"`
	RelationChoicesExplicit bool     `json:"relation_choices_explicit"`
	OldRetainedByDefault    bool     `json:"old_retained_by_default"`
	AutomaticRetargetAll    bool     `json:"automatic_retarget_all"`
}

type renumberingGuidance struct {
	Command                     string `json:"command"`
	OrdinaryAllocationMonotonic bool   `json:"ordinary_allocation_monotonic"`
	DeletedIDsReusedOrdinarily  bool   `json:"deleted_ids_reused_ordinarily"`
	SoleNumberingReset          bool   `json:"sole_numbering_reset"`
	TwoPhase                    bool   `json:"two_phase"`
	ApplyTokenRequired          bool   `json:"apply_token_required"`
	CompleteMapping             bool   `json:"complete_mapping"`
	ExternalScopeWarning        bool   `json:"external_scope_warning"`
	TUIHotkey                   bool   `json:"tui_hotkey"`
}

func runGuidance(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("guidance", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "output versioned JSON")
	fs.Usage = func() { writeGuidanceUsage(fs.Output()) }
	if err := fs.Parse(flagsFirst(args, map[string]bool{})); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return fmt.Errorf("guidance does not accept positional arguments")
	}
	output := identityGuidance()
	if *jsonOutput {
		return writeIndentedJSON(stdout, output)
	}
	fmt.Fprintln(stdout, "Statement authoring contract:")
	fmt.Fprintln(stdout, "- Capture accepted facts and values as truth-apt propositions, not questions or prompts.")
	fmt.Fprintln(stdout, "- Disconnected premises are ordinary investigation state: they may later prove useful, remain irrelevant, or turn out to be red herrings.")
	fmt.Fprintln(stdout, "- Keep questions in conversation or adjacent notes until they can be stated as propositions.")
	fmt.Fprintln(stdout, "- Keep speculative hypotheses, rival explanations, and brainstorming outside Cludia until explicit recorded premises are intended to prove them.")
	fmt.Fprintln(stdout, "- Use --truth U for a recorded leaf proposition whose truth is genuinely uncertain, not merely for a theory that may or may not be true; capture defaults to --truth T.")
	fmt.Fprintln(stdout, "- An authored T records that a premise was accepted, not that it was verified; keep a separate record of who checked which premise against which source.")
	fmt.Fprintln(stdout, "- Cludia does not author confidence scores or probabilities.")
	fmt.Fprintln(stdout, "- Only leaf premises and leaf counterpoints carry authored truth; sourced statements store U.")
	fmt.Fprintln(stdout, "- Effective truth is calculated with grounded three-valued support and defeat semantics and is never persisted as cache state.")
	fmt.Fprintln(stdout, "- Human reads show premise/counterpoint truth as T/F/U and lemma/conclusion provability as ⊢/◇/⊬ (proven/possibly proven/not proven).")
	fmt.Fprintln(stdout, "- A derived ⊬ means the current argument does not prove the proposition; it does not prove the proposition false.")
	fmt.Fprintln(stdout, "- Use evaluate to inspect the complete overlay and normalize-truth to repair legacy sourced T/F tokens.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Statement composition contract:")
	fmt.Fprintln(stdout, "- A statement asserts something about the subject of the inquiry, never about the workspace (\"the earlier finding\", \"the main conclusion\"); a reader who has never seen the workspace should understand it.")
	fmt.Fprintln(stdout, "- Statement text carries no workspace IDs or slugs: restate the needed fact or add that statement as a source. External identifiers such as ticket or document numbers are fine.")
	fmt.Fprintln(stdout, "- State what is true, not how it came to be known: omit phrases such as \"turns out\", \"now confirmed\", or \"previously thought\". The ledger shows the support; the history of the inquiry belongs outside the workspace.")
	fmt.Fprintln(stdout, "- Record one claim per statement, premises included. A premise whose clauses could each be true or false alone, and cited alone, is a lemma posing as a premise: capture the clauses as premises and derive the claim. A dated sequence of events may stay in one statement unless one event must be cited on its own.")
	fmt.Fprintln(stdout, "- A lemma or conclusion states only what follows: if A and B give C, its text is C, not \"C, because A and B\" or \"A, so C\". The ledger shows the reasons.")
	fmt.Fprintln(stdout, "- Include no examples the claim does not need.")
	fmt.Fprintln(stdout, "- A statement stands on its own, with no \"as discussed above\" or \"as established\"; it reads the same wherever it appears.")
	fmt.Fprintln(stdout, "- Date time-bound statements: a claim about the current or latest state goes false without anyone noticing, while the same observation with its dates stays true. Avoid unscoped \"now\", \"currently\", and \"yet\".")
	fmt.Fprintln(stdout, "- Prefer wording that needs no upkeep, such as a dated observation or a mechanism that lasts, when the claim loses nothing by it. A current-state claim that cannot be worded that way starts with \"As of <date>\" and is re-dated whenever it is rechecked and still holds.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Inference authoring contract:")
	fmt.Fprintln(stdout, "- A derivation asserts sufficiency: if every source is true, the target must be true. If the target could still be false with every source true, the counterexample names a missing premise.")
	fmt.Fprintln(stdout, "- When the argument relies on a link that no source states, add that link as its own premise rather than leaving it implicit.")
	fmt.Fprintln(stdout, "- Every source must be needed for that sufficiency. Corroborating evidence, another example, or a result that only makes the target more likely is not a source.")
	fmt.Fprintln(stdout, "- A general rule does not follow from a few cases; derive what the cases show, with their dates or scope.")
	fmt.Fprintln(stdout, "- Do not rest a conclusion on a share (\"most\", \"usually\") when the existence of a case suffices; a conclusion that depends on a share stops following when the share changes.")
	fmt.Fprintln(stdout, "- Prefer two or three sources per inference. A larger source set usually hides a sub-claim that deserves its own lemma, which is why more than three sources produces concludia_junctor_sources_many: group related sources into an intermediate lemma and derive from it.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Fact and value contract:")
	fmt.Fprintln(stdout, "- Use --kind value for positions held by the workspace's owner, meaning the person or group the workspace reasons for, and for derived statements of what should happen. Everything observed uses --kind fact.")
	fmt.Fprintln(stdout, "- Another party's requirement, plan, or decision is a fact: state the requirement, plan, or decision itself, with whose it is and its date.")
	fmt.Fprintln(stdout, "- State the claim, not the report: a premise asserts what is true, with its source in parentheses if useful. Never make \"X said\" or \"X reports\" the claim, and never attribute a statement to the owner: what the owner says is recorded as a fact or a value.")
	fmt.Fprintln(stdout, "- Derive a narrow value from a deeper value plus facts where possible. An underived value is a starting point the owner vouches for directly; keep those few and general.")
	fmt.Fprintln(stdout, "- A value that reads as a plan or a choice needs an argument from a deeper value plus facts.")
	fmt.Fprintln(stdout, "- When the owner decides against something, delete the statement that argued for doing it rather than adding one not to do it; a statement that something will not happen carries no force toward a conclusion.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Defeat authoring contract:")
	fmt.Fprintln(stdout, "- A defeat is a semantic relation with grounded truth consequences, not a caution label or annotation.")
	fmt.Fprintln(stdout, "- Ground a counterpoint in case-specific record information that identifies an actual defect in the exact premise or inference it targets.")
	fmt.Fprintln(stdout, "- Undermine a premise only when accepting the counterpoint would make that premise false or materially out of scope.")
	fmt.Fprintln(stdout, "- Undercut an inference only when accepting the counterpoint means those sources do not suffice for that target.")
	fmt.Fprintln(stdout, "- Counterpoint a counterpoint only when the new statement defeats the earlier objection.")
	fmt.Fprintln(stdout, "- Bare possibility, an unsupported rival explanation, absence of direct proof, or residual uncertainty is not automatically a defeat.")
	fmt.Fprintln(stdout, "- Keep a mere qualification in conversation or an adjacent note; if it exposes a real defect, repair or narrow the exact inference.")
	fmt.Fprintln(stdout, "- Use evaluate to inspect which counterpoints are IN, OUT, or UNDECIDED and which truths they change.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Workspace maintenance contract:")
	fmt.Fprintln(stdout, "- A workspace is an argument, not a status tracker: keep statements that do or might carry logical force toward a conclusion, and add nothing merely because it is new.")
	fmt.Fprintln(stdout, "- History is not a reason to keep a statement: a claim about a resolved matter stays only while it is evidence toward a current conclusion, and re-dating a statement keeps it current without justifying it.")
	fmt.Fprintln(stdout, "- Supersede, never contradict. When new evidence makes a statement false, add and justify the corrected statement, retarget its dependents with replace, and delete the old statement in the same pass; if the corrected fact bears on no conclusion, delete the old statement alone. Then search for other statements the new fact makes false: two statements that disagree must not both stand.")
	fmt.Fprintln(stdout, "- Record current understanding only: replace a wrong statement rather than keeping it with a correction attached. A counterpoint that remains a live, valid objection is the exception.")
	fmt.Fprintln(stdout, "- In a shared workspace, treat a statement or relation that another author changed or removed as deliberate: re-read it and raise a concern if it looks wrong, but do not restore it from memory or an earlier transcript.")
	fmt.Fprintln(stdout, "- An agent applies these contracts immediately before each add, add-batch, derive, edit, or replace that would persist a statement or inference, not once at the start of a session.")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Statement identity contract:")
	fmt.Fprintln(stdout, "- IDs are required durable proposition-record identities.")
	fmt.Fprintln(stdout, "- Text edits require --same-proposition; Cludia does not verify semantic equivalence.")
	fmt.Fprintln(stdout, "- Truth- and kind-only edits do not require --same-proposition.")
	fmt.Fprintln(stdout, "- Slugs are optional mutable aliases with one current value and no retained alias history.")
	fmt.Fprintln(stdout, "- Focused authoring uses monotonic canonical P/L/C/CP/J IDs; deleted numbers are not reused during ordinary mutation.")
	fmt.Fprintln(stdout, "- Promoting an existing premise to a lemma retires its P ID, assigns the next L ID, rewrites modeled references, and reports previous_id/current_id plus an external-reference warning.")
	fmt.Fprintln(stdout, "- Scripted capture must not predict generated IDs across mutations; omit --id and read statement.id from each successful add --json result.")
	fmt.Fprintln(stdout, "- An explicit ID is accepted only when it is the role-appropriate exact next ID recorded by cludia-next-ids.")
	fmt.Fprintln(stdout, "- Use add-batch schema 2 for all-or-nothing statement, AND-derivation, and typed-defeat authoring with caller-key mappings.")
	fmt.Fprintln(stdout, "- In schema 2 relations, {\"key\":\"...\"} names a new batch element and {\"id\":\"P1\"} names a pre-existing durable element; slugs and tentative generated IDs are not references.")
	fmt.Fprintln(stdout, "- New schema 2 derivation targets receive their final L IDs directly; leave derivations and defeats empty for statement-only capture.")
	fmt.Fprintln(stdout, "- A batch dry-run mapping is tentative; use IDs from the applied mutation result for later references.")
	fmt.Fprintln(stdout, "- Before deleting a challenged element, remove attached counterpoints with remove-counterpoint; use delete --dry-run to inspect structural effects.")
	fmt.Fprintln(stdout, "- Materially different propositions receive new IDs; audit each relation before retargeting.")
	fmt.Fprintln(stdout, "- Material replacement uses replace --dry-run followed by the same explicit relation choices and --apply-token; there is no retarget-all mode.")
	fmt.Fprintln(stdout, "- Identifier compaction uses renumber --dry-run followed by --apply-token; it is the sole numbering reset and reports a complete mapping plus external-reference warning.")
	fmt.Fprintln(stdout, "- These rules do not assume any particular workspace organization or use case.")
	return nil
}

func identityGuidance() guidanceOutput {
	return guidanceOutput{
		SchemaVersion:  outputSchemaVersion,
		UseCaseNeutral: true,
		StatementAuthoring: statementAuthoringGuidance{
			TruthAptRequired: true, QuestionsSupported: false,
			QuestionAlternative:             "conversation or adjacent notes",
			HypothesesAsUnknownPropositions: false, UnknownTruthFlag: "--truth U",
			DefaultTruth: "T", AuthoredTrueMeans: "accepted, not verified",
			VerificationRecordSeparate: true, ConfidenceSupported: false,
		},
		StatementComposition: statementCompositionGuidance{
			SubjectNotWorkspace: true, WorkspaceIDsInText: false, DiscoveryHistoryInText: false,
			OneClaimPerStatement: true, OneClaimAppliesToPremises: true, DatedEventSequenceException: true,
			DerivedTextRestatesReasons: false, UnneededExamples: false, SelfContained: true,
			TimeBoundClaimsDated: true, PreferUpkeepFreeWording: true,
			CurrentStatePrefix: "As of <date>", RedateWhenRechecked: true,
		},
		InferenceAuthoring: inferenceAuthoringGuidance{
			SourcesSufficient: true, EverySourceNecessary: true, CorroborationIsSource: false,
			MissingLinkAsPremise: true, GeneralRuleFromFewCases: false, ShareWhenExistenceSuffices: false,
			PreferredMaxSources: 3, ManySourcesWarning: "concludia_junctor_sources_many",
			GroupIntoIntermediateLemma: true,
		},
		FactsAndValues: factsAndValuesGuidance{
			ValueKindFor:                   []string{"positions held by the workspace owner", "derived statements of what should happen"},
			ObservedKind:                   "fact",
			OtherPartyPositionKind:         "fact",
			OtherPartyPositionStates:       []string{"the requirement, plan, or decision itself", "whose it is", "its date"},
			ReportAsClaim:                  false,
			DeriveNarrowValues:             true,
			UnderivedValuesFewAndGeneral:   true,
			PlanOrChoiceValueNeedsArgument: true,
			NegativeStrategies:             false,
		},
		TruthEvaluation: truthEvaluationGuidance{
			AuthoredTruthLeafOnly: true, ManualRoles: []string{"premise", "counterpoint"},
			EffectiveCalculated: true, EffectivePersisted: false,
			EvaluationVersion: 1, Mode: "grounded", DefeatsIncluded: true,
			EvaluateCommand: "evaluate", NormalizeCommand: "normalize-truth",
		},
		DefeatAuthoring: defeatAuthoringGuidance{
			ChangesEffectiveTruth: true, GroundedAcceptanceApplies: true,
			UndermineWhen:              "accepting the counterpoint would make the premise false or materially out of scope",
			UndercutWhen:               "accepting the counterpoint means the stated sources do not suffice for that target",
			CounterpointWhen:           "the new counterpoint defeats the earlier counterpoint",
			CaveatAutomaticallyDefeats: false,
			NonDefeatExamples:          []string{"bare possibility", "absence of direct proof", "residual uncertainty"},
			NonDefeatAlternatives:      []string{"conversation", "adjacent note", "repair or narrow the exact inference"},
			InspectionCommand:          "evaluate",
		},
		WorkspaceMaintenance: workspaceMaintenanceGuidance{
			ArgumentNotStatusTracker:     true,
			KeepWhen:                     "the statement does or might carry logical force toward a conclusion",
			HistoryReasonToKeep:          false,
			SupersedeSteps:               []string{"add and justify the corrected statement", "retarget dependents with replace", "delete the old statement in the same pass", "search for other statements the new fact makes false"},
			ContradictingStatementsStand: false, CorrectionAttachedToWrong: false,
			SharedChangesDeliberate: true, RestoreFromMemory: false,
			ChecksAtEachWrite: true, WriteCommands: []string{"add", "add-batch", "derive", "edit", "replace"},
		},
		StatementIdentity: statementIdentityGuidance{
			IDRequired: true, IDMeaning: "durable proposition record identity",
			MateriallyDifferentGetsNewID: true, SemanticEquivalenceMechanical: false,
			RolePrefixesCurrent: true, PremisePromotionChangesID: true,
			PremisePromotionMappingFields:   []string{"previous_id", "current_id"},
			PremisePromotionExternalWarning: true,
		},
		TextEdits: textEditGuidance{
			SamePropositionRequired: true, Flag: "--same-proposition", TruthKindRequireFlag: false,
		},
		Slugs: slugGuidance{
			Optional: true, Mutable: true, OldAliasesRetained: false, RelationsUseIDs: true,
			Operations: []string{"--slug", "--from-text", "--clear"}, ExternalScopeWarning: true,
		},
		ScriptedAuthoring: scriptedAuthoringGuidance{
			PredictGeneratedIDs: false, ExplicitIDFlag: "--id", ExplicitIDMustEqualNext: true,
			CustomIDsAuthored: false, NextIDsMetadata: "cludia-next-ids", AddResultIDField: "statement.id",
			SuccessfulMutationResultAuthoritative: true, AtomicBatchCommand: "add-batch",
			BatchInputSchemaVersion: 2, BatchResultMappingField: "statements, derivations, and defeats", BatchDryRunMappingTentative: true,
		},
		Deletion: deletionGuidance{
			DryRunAvailable: true, DryRunFlag: "--dry-run", RemoveAttachedCounterpointsFirst: true,
			CounterpointRemovalCommand: "remove-counterpoint",
		},
		MaterialReplacement: materialReplacementGuidance{
			EditCommandAppropriate: false,
			CurrentPrimitiveSteps:  []string{"add and justify new statement", "dry-run explicit relation choices", "apply the state-bound plan", "retain or explicitly delete old statement"},
			Command:                "replace", TwoPhase: true, DryRunRequired: true, ApplyTokenRequired: true,
			RelationChoicesExplicit: true, OldRetainedByDefault: true, AutomaticRetargetAll: false,
		},
		Renumbering: renumberingGuidance{
			Command: "renumber", OrdinaryAllocationMonotonic: true, DeletedIDsReusedOrdinarily: false,
			SoleNumberingReset: true, TwoPhase: true, ApplyTokenRequired: true,
			CompleteMapping: true, ExternalScopeWarning: true, TUIHotkey: false,
		},
	}
}

func writeGuidanceUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: cludia guidance [--json]")
	fmt.Fprintln(w, "Explain evidence capture, statement composition, inference sufficiency, facts and values, leaf truth, derived provability, grounded defeats, workspace maintenance, and the use-case-neutral identity, allocation, edit, replacement, and renumbering contract.")
}
