# Changelog

## 1.7.0 (2027-01-01)

- New workspaces allocate E (Ergo) inference IDs. Existing J counters
  and metadata-free files retain J allocation. Cludia 1.6.0 reads E.
- Preview and apply `convert-ergo` to move numbered J inferences and
  their objections to E without compaction. Occupied IDs block conversion.
  Synchronization requires Concludia 0.76.0 or later. Graph schema 3,
  batch schema 2 and evaluation schema 2 are unchanged.
- Workspaces with live conversion pairs require this release. The v2
  counter prevents Cludia 1.6.0 from rewriting or exporting stale history.
  Repeat previews expose surviving `inferenceRenames` separately from
  `proposed_renames`. Deletion prunes history. Renumbering warns on lost
  pairs. E-native workspaces stay on v1.

## 1.6.0 (2027-01-01)

- Read v1 `E` (Ergo) and historical `J` inference counters. Keep the recorded
  prefix and allocate above both sets of numbers. New workspaces still use J.
  Cludia 1.5.0 cannot open workspaces with E counters.
- Preserve distinct E7 and J7 references through editing, batch operations,
  TUI inspection and rooted export. Historical anonymous numbering stays
  unchanged. Graph schema 3 and batch schema 2 remain compatible. Schema 2
  guidance adds `scripted_authoring.inference_identity`.

## 1.5.0 (2026-12-30)

- Author mutually supporting reasoning when every inference in the loop
  has independent effective proof. Existing loops remain editable after
  objections or lost grounds. Dependency cycles through defeats remain invalid.
- Inspect circular sources, unsupported loops and their downstream effects
  in evaluation, Ledger and Statement Detail. An undercut of a supported
  objection’s inference also counts as a reply for grounded acceptance.
- Check all loops for fresh Concludia journal import on strict validation
  and export. Root inspection preserves the complete closure. Preview
  expansions with `add-source --dry-run`.
- Evaluation advances to schema 2. Read inference `status`, optional
  `circular_sources` and statement `proof_warning` separately from truth.
  Graph schema 3, ordinary response and batch schema 2, and file syntax
  remain unchanged. Older Cludia releases reject cyclic files.

## 1.4.1 (2026-12-29)

- Rooted export now preserves a counterpoint of a supported counterpoint
  along with every supporting inference. Concludia servers through 0.73.4
  still reject this combination on import. Use a server with the matching
  validation update.
- Concludia validation now reports `concludia_value_premise_defeat` for
  direct challenges to value premises. Challenges to an inference that
  uses a value remain valid. Local workspace rules, file syntax, JSON
  schemas and evaluation are unchanged.

## 1.4.0 (2026-12-28)

- Every `AND` clause now has its own ID, even with one source. Inspect the
  IDs in Ledger and Detail. An undercut disables only the named inference.
- Use `derive --allow-single-source` or set `"allow_single_source": true`
  on an individual schema 2 batch derivation. You can add to or replace a
  sole source. Removing a source must leave at least two.
- Historical `AND(P1)` links become identified inferences. Reads leave files
  untouched. Saves write explicit labels that Cludia 1.3.0 and earlier
  cannot read. Review `inference_reference_ambiguous` before interchange.
  One-source `OR` and empty source references now produce errors. Check the
  original intent and use an explicit AND only if the source suffices.
- Graph schema 3 remains compatible with Concludia 0.72.0. All inferences
  appear in `junctors`. Other response schemas and evaluation versions are
  unchanged. Refresh pending two-phase plans after upgrading because the
  document representation used to bind tokens has changed.

## 1.3.0 (2026-12-27)

### Changed

- `list --json`, `component --json` and `root --json` now return schema 3
  for graph results. They omit `direct_supports` when the array is empty.
  Nonempty arrays retain every relationship. For `root`, this change applies
  inside `document`. The numeric count in `stats` is unchanged.
- Scripts should treat an absent array as empty. Concludia 0.71.5 expects
  schema 2 for imports and label comparison. Use Cludia v1.2.0 for those
  operations until your Concludia instance accepts schema 3.
- Other responses, including structured failures, remain on schema 2.
  This release leaves `.arg` files, authoring, evaluation and edit tokens
  unchanged.

## 1.2.0 (2026-12-11)

### Added

- `cludia guidance` offers an advisory review of claim wording, temporal
  scope, attribution, acceptance, facts and values. It asks authors to check
  that each source is needed and that the sources together suffice for a
  new `AND` inference. The same advice appears in the new `authoring_review`
  array in `guidance --json` (CLI schema 2). Existing fields, validation,
  and `.arg` behavior are unchanged.

## 1.1.0 (2026-10-01)

### Changed

- The TUI now supports `/` search across statement IDs, slugs, and text, with
  live results, exact-reference preselection, and Enter to inspect relationships.
  Escape restores search results and then the originating view. Search reuses
  the CLI query and does not change `.arg` or JSON schemas.
- In the TUI, `t` selects the first statement and scrolls to the beginning when
  already in Top. Returning to Top from Detail or Ledger still preserves your
  place.

## 1.0.1 (2026-08-31)

### Changed

- Human CLI and TUI reads now present premises/counterpoints with literal
  `T/U/F` and lemmas/conclusions with Concludia-compatible `⊢/◇/⊬`
  provability. Fixed-width Top, Ledger, and Detail values are centered beneath
  a centered `∴` header rather than calling every value truth or status.
- The TUI applies warning color to the displayed truth/proof value under the
  exact same material-defeat condition as the durable `!` marker; selection
  styling takes precedence and `!` preserves the signal without color.
- Agent guidance now distinguishes accepted disconnected evidence from
  speculative hypotheses, reserves `U` for genuinely uncertain recorded
  propositions, and requires case-specific, exact-scope counterpoints rather
  than bare possibilities or unsupported rival explanations.

### Compatibility

- `.arg`, CLI JSON schema 2, batch schema 2, and evaluation schema 1 are
  unchanged. JSON continues exposing `effective_truth: "T"|"U"|"F"`; the
  role-aware proof glyphs are human presentation only.

## 1.0.0 (2026-08-30)

### Added

- A local, file-first reasoning workflow with scriptable CLI commands and a
  terminal navigator for Top, Statement Detail, and Derivation Ledger views.
- Permissive Cludia `.arg` workspaces with lossless reading of supported
  ordinary Concludia files and complete rooted Concludia export.
- Deterministic three-valued truth propagation with grounded undermines,
  undercuts, and recursive counterpoint acceptance.
- Atomic batch authoring and shared clone-returning mutation operations across
  CLI and TUI persistence paths.
- Monotonic role-consistent IDs, premise-to-lemma promotion, explicit material
  replacement, reviewed whole-document renumbering, durable statement order,
  and selected-inference Ledger reads.

### Compatibility

- `profile="cludia"` is the stable permissive profile. Legacy
  `profile="workspace"` files remain readable and migrate on their next
  successful durable save; reads, dry runs, and failed operations do not
  rewrite them.
- New Cludia files omit graph artifact `meta version`; imported authored values
  are preserved and remain distinct from Cludia's software and `.arg` syntax.
- Cludia 1.x guarantees reading prior Cludia `.arg` files and supported ordinary
  Concludia `.arg` files without silent loss.
- Human CLI and JSON contracts may evolve during 1.x. Incompatible JSON changes
  require a schema-version bump and release-note disclosure; older schemas need
  not remain implemented. Version 1.0.0 uses CLI schema 2, batch schema 2, and
  evaluation schema 1.
