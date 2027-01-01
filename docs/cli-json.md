# CLI process and JSON contract

## Scope

This document defines the process-level contract for scripts and external
agents invoking `cludia`. It complements the response-family field contracts
tested with each command.

## Exit status and streams

Successful commands exit with status `0`. Failed commands exit nonzero.

For a recognized command with valid command-line syntax and `--json`:

- success writes exactly one indented JSON object followed by a newline to
  standard output;
- structural, validation, domain, stale-plan, and other expected operation
  failures write exactly one structured JSON failure object to standard output
  and exit nonzero;
- warnings on successful commands appear only in the JSON `diagnostics` array;
- standard error is empty for those structured successes and expected
  structured failures.

Command-line usage failures are different because the process may not have a
valid response request to execute. Missing arguments, unknown flags, invalid
flag combinations, and unknown commands write human-readable usage or error
text to standard error, write nothing to standard output, and exit nonzero even
when `--json` appeared among the incomplete arguments.

Without `--json`, normal results and validation diagnostics are written to
standard output. Usage and dispatch errors are written to standard error.

Unexpected process failures that cannot be represented as an operation result
may write a human-readable error to standard error and exit nonzero. Callers
must always inspect the exit status before interpreting either stream.

## JSON versions and response families

Every structured top-level response contains integer `schema_version`.
Scripts must read this field and reject versions they do not support.

| Response family | Schema |
|---|---|
| Graph results from `list`, `component` and `root` | 3 |
| Other results, including `components`, `export` and structured failures | 2 |

Schema 3 represents each inference as a junctor with one ID, a connector,
a nonempty `sources` array and one target. `AND` admits one source. `OR`
requires at least two. Use `junctors` on list and component results and
`document.junctors` on root results. Match undercuts by `junctor_id` and
`at_target`. Never collapse records by endpoint equality.

Inference IDs are case-sensitive strings. Keep the full label in every
request, mapping, evaluation, diagnostic and defeat. E7 and J7 can coexist.
A batch `id` names an exact pre-existing ID. Positional DSL references and
prefix substitution are unavailable in JSON. Use caller keys for new records.
The schema 2 `renumber` receipt retains `J` as the numeric inference slot in
`next_ids_before` and `next_ids_after` for both counter spellings. Read the
full IDs from `junctor_ids`. Schema 2 guidance adds
`scripted_authoring.inference_identity`. See [interchange examples](../testdata/ergo/).

No graph has direct supports, so schema 3 omits the optional `direct_supports`
array. Summary counts retain integer zero. Schema 2 deletion receipts retain
`direct_supports_removed: []` and replacement incident objects retain
`direct_supports: []`. Relations and ledger rows use the existing `junctor`
type. These are the same fields and meanings as before.

Batch derivations can now include the optional boolean
`"allow_single_source": true`. It defaults to false and applies only to that
derivation. A missing opt-in fails with `derive_sources_too_few`. The CLI
equivalent is `derive --allow-single-source`.

Batch input carries its own independent schema version. The current and only
supported version is 2, the atomic statement, derivation, and defeat
transaction. Grounded evaluation objects also carry an independent evaluation
schema version, which is currently 2.

In grounded evaluation v2, each `evaluation.junctors[]` entry identifies
`id` and `target`. Its `effective_truth` measures the source group. Its
`status` is `independent`, `circular`, `defeated`, `unproven` or
`unsupported_loop`. For a circular use, `circular_sources` lists the true
sources lost when withholding the target. For example E19 can have truth T,
status circular and sources lost ["L16"] while L8 remains T. Evaluated
junctor summaries, Ledger derivations and selected inferences also expose
status and optional witnesses. Durable `root.document` remains unchanged.

An evaluated statement may have a `proof_warning` of `circular` (at least one
incoming use), `unsupported_loop` or `depends_on_unsupported_loop`.
`challenged` still compares base and effective truth. Workspace warnings
use those codes or `loop_not_independent` for defeated or unproven loop uses.
Admission failures use `relation_cycle` or `support_self`. A failed fresh
check can coexist with successful inspection and `root.exportable=false`.
Graph response envelopes remain schema 3. Read the nested evaluation version
separately.

`effective_truth` remains `T`, `U`, or `F` in JSON. Human presentation is
role-aware: premises and counterpoints show those literal values, while lemmas
and conclusions render them as `⊢`, `◇`, and `⊬`. No `proof_status` field is
added in schema 2; callers can combine statement role with effective truth when
they need the human interpretation.

Within one schema version, field names, JSON types, meanings, and required
collection behavior are stable for each response family. An incompatible
change to those shapes or meanings requires a schema-version change. Stable
diagnostic codes may be added as new failure cases are recognized without
changing the response schema.

Cludia 1.x does not retain old JSON schema implementations indefinitely.
Incompatible changes increment the applicable schema version and are disclosed
in release notes; callers upgrade with the installed client. The durable 1.x
compatibility promise applies to `.arg` files rather than old CLI requests.

Each command's tests assert its exact top-level key set. Nested public mappings
whose fields are part of a mutation protocol, such as derive role changes and
renumber mappings, are likewise contract-tested.

`guidance --json` includes an `authoring_review` array. Each entry has a
stable `topic` string and an `advice` string shared with human output. Select
entries by topic. Wording and display order may change. These prompts guide
semantic review and have no effect on validation, saving, or export.

Selected ledger reads add `selected_inference`, containing the selected
junctor, its `effective_truth`, `disabled_by_undercut`, whether other root
justifications were omitted, and whether those omitted routes change the
root's overall truth. Junctor effective truth remains the calculated result of
its sources; disabling its target edge does not rewrite that truth. Normal
complete ledger reads omit this object.

## Collections and diagnostics

Public collection fields are encoded as arrays. An empty collection is `[]`,
not `null` and not an omitted field, unless that field is explicitly documented
as optional for its response family.

Diagnostics contain stable `code`, `message`, `severity`, and element context;
line is included when known. Human-readable messages may improve without a
schema change. Scripts should branch on `code`, not parse `message` text.

Warnings do not change a successful exit status. Any error-severity diagnostic
makes the operation unsuccessful.

## Mutation timing and atomicity

An applied mutation validates the complete resulting document and saves it
atomically before writing its success response. A dry run validates and reports
the proposed result without writing or consuming identifiers.

Expected mutation failure, including a stale two-phase token, writes no
workspace change. File-creation and export commands also refuse partial output.

The response is emitted after persistence. Therefore, an output transport
failure such as a closed stdout pipe can occur after a mutation has committed.
When delivery is uncertain, the workspace file is authoritative and the caller
must re-read it before retrying. State-bound two-phase operations remain safe to
retry only by obtaining a fresh plan when the prior outcome is unknown.

## Representative cases

| Case | Exit | stdout | stderr | Write |
|---|---:|---|---|---|
| Successful `--json` read | 0 | One success object | Empty | None |
| Successful `--json` mutation | 0 | One success object | Empty | Atomic |
| Successful `--json --dry-run` | 0 | One dry-run object | Empty | None |
| JSON validation/domain failure | Nonzero | One failure object | Empty | None |
| Stale JSON apply token | Nonzero | One failure object | Empty | None |
| Usage or flag failure | Nonzero | Empty | Human usage/error | None |

## Ergo conversion

New workspaces use E. Historical files without a counter use J, and
recorded prefixes govern allocation and renumbering. Run
`convert-ergo FILE --dry-run --json`, inspect the full result, then run
`convert-ergo FILE --apply-token TOKEN --json` with its `plan_token`.
The schema 2 receipt has `schema_version`, `action` (`convert-ergo`),
`dry_run`, `changed`, `profile`, `document`, `plan_token`, `changes`,
`diagnostics` and the following fields.

- `next_ids_before` and `next_ids_after` are effective v1 or v2 metadata
  strings including the prefix. A counter-only switch counts as a change.
- `proposed_renames` maps just the J IDs converted by this operation.
  A repeat returns `{}` here, including in the apply receipt.
- `inferenceRenames` is the complete surviving original-to-current map
  after the proposed or applied operation. For synchronization use an
  applied receipt or a fresh no-change preview. The empty map is `{}`.
  Keep this field separate from the schema 3 graph.
  Filter it as described in [interoperability](concludia-interoperability.md).

`ergo_id_collision` identifies each blocked source and names its occupied
destination. `ergo_plan_stale` requires another preview. Neither returns
an applicable token. A no-op has `changed: false` and `changes: []`.
See the [repeat receipt](../testdata/ergo/converted.repeat.json).
`ergo_history_requires_v2` warns when the workspace first requires the
new reader. `ergo_serialization_failed` blocks a lossy round trip.
On `ergo_save_failed`, inspect the workspace before retrying.

Renumber preview and apply report one `ergo_history_removed` warning
per lost pair. Its `element` is the pre-renumber E ID. Join against
the preceding conversion map for the historical J ID. An unchanged
inference keeps its pair even if statement IDs change.
