# `.arg` Cludia Profile

## Status

This document defines Cludia's stable relaxed validation profile over
Concludia's existing text `.arg` syntax. Its metadata and CLI name is `cludia`.
The shared syntax is unchanged.

## Design

The syntax and its validation profile are separate concerns.

The shared syntax represents:

- one document header and metadata;
- statements with roles, kinds, IDs, optional slugs, truth tokens, and text;
- `AND` and `OR` support clauses;
- premise-scope defeats;
- inference-scope defeats;
- counterpoint-scope defeats.

Concludia applies publication-oriented validation: the graph is connected,
isolated statements are errors, premises are support leaves, and a root can be
chosen.

The Cludia profile relaxes topology during discovery while retaining
referential integrity and cycle safety.

## Header and metadata

A new Cludia workspace uses the existing header and profile metadata:

```text
argument case-id "Case title"
meta profile="cludia"
```

Cludia does not add `meta version` to a new workspace. When imported or
explicitly authored, that optional value describes a Concludia graph/artifact
revision. It is not the Cludia software version and MUST NOT silently become a
syntax version. A future language-level format version is an open design
decision.

Legacy `profile="workspace"` remains an input alias for this profile. Reads do
not modify the file. Dry-run mutation receipts report an `updated` change for
profile metadata, and the next successful durable save rewrites the value to
`profile="cludia"` atomically. Failed operations leave the legacy marker
unchanged. The `--profile` flag accepts the canonical names `cludia` and
`concludia`, not the legacy file alias.

If `profile` is absent, the document retains ordinary Concludia semantics. The
new tool may still open it in workspace mode without rewriting the file.

Focused Cludia authoring records exact next numeric IDs in one metadata value:

```text
meta profile="cludia", cludia-next-ids="v1;P=2;L=1;C=1;CP=1;E=1"
```

The fifth counter can also be spelled `J`, as in
`v1;P=2;L=1;C=2;CP=2;J=50`. Both spellings use v1. Supplying both keys,
even with equal values, is invalid. Preserve the key on save. New files
use E. Metadata-free imports retain J until explicit conversion. Cludia 1.5.0 rejects E metadata.

The five namespaces advance independently. Deletion leaves gaps and does not
lower these values. Existing files without the field remain compatible and
bootstrap it from their current canonical IDs when an ID-creating or
ID-deleting mutation next succeeds. Malformed versions or values are errors;
values behind IDs already present are diagnosed and safely advanced by the
next such mutation.

For focused allocation, count canonical E and J suffixes together across
statement and inference IDs. With `E=50`, E7 and J42, allocate E50. With
`J=50` and E60, warn and allocate J61. A supplied ID must match the entire
expected ID. Anonymous clause numbering follows
[ADR 0018](decisions/0018-ergo-labels.md).

### Conversion history

Only workspaces containing surviving J-to-E conversions use the v2
counter. They require Cludia 1.7.0 or later. Cludia 1.6.0
rejects the counter, including on renumber and rooted export.

```text
meta profile="cludia", cludia-next-ids="v2;P=2;L=1;C=2;CP=2;E=50;renames=J42:E42,J7:E7"
```

Use the five counters with E, followed by a nonempty comma-separated
list of explicit `J<number>:E<number>` pairs in the quoted value.
Writers sort by original ID lexicographically. Suffixes must be equal,
positive canonical decimals with a representable successor. Each source
must be unique and retired. Each destination must be a distinct live
inference. Reject malformed, duplicate, conflicting or dangling entries
with `next_ids_invalid`. A stale numeric counter still advances safely.
A missing map conveys no correspondence.

`convert-ergo` adds pairs only for canonical J inferences actually
converted, including resolved historical clauses. Keep them across edits,
prune on removal and drop each pair whose inference ID changes during
renumbering. Return to v1 when the last pair goes away. Rooted export
omits this entire metadata value. See [ADR 0019](decisions/0019-ergo-writer.md).

## Statements

Examples:

```text
premise[fact] P1:broken-window ::T "The window was broken from inside."
premise[value] P2:avoid-accusation ::T "We should not accuse someone without a sufficient argument."
lemma[fact] L1:staged "The apparent burglary was staged."
conclusion[fact] C1:final-finding "The apparent burglary was staged."
```

Focused capture defaults to `premise[fact] ... ::T`. Truth tokens remain the
existing `T`, `F`, and `U`; no numerical confidence field is introduced.
Disconnected captured premises are accepted facts or values whose relevance is
not yet known; isolation does not make them hypotheses. `U` records genuine
uncertainty about a proposition that belongs in the record. Speculative
hypotheses and rival theories remain external until explicit recorded premises
are intended to establish them.

Only unsourced premises and unsourced counterpoints carry authored truth.
Sourced statements store `U` and receive calculated effective truth under ADR
0014. Imported sourced `T`/`F` tokens are preserved and warned about until the
explicit state-bound `normalize-truth` repair is applied.

The statement ID is required durable identity. The slug remains optional and is
a mutable human-readable alias with one current value; durable relations are
resolved and canonically written by ID. Text edits that preserve an ID require
explicit same-proposition intent under ADR 0007.

Unqualified references follow ADR 0012: exact durable IDs take precedence over
statement slugs. Imported slug/ID collisions are preserved and warned about so
ordinary Concludia files remain readable. Focused slug generation and mutation
do not create new collisions with statement or junctor IDs.

Statement declaration sequence is the durable general order. Reordering moves
the complete statement block, including support clauses attached to that target,
without changing any modeled relation. Top, search, components, rooted export,
and deterministic plans observe this sequence. Dependency-constrained views may
use it only as a preference. No separate Top or Ledger order is stored.

Focused creation authors only canonical role-appropriate IDs (`P`, `L`, `C`,
or `CP` plus a positive decimal suffix) and accepts an explicit ID only when it
is the exact recorded next value. Focused premise-to-lemma promotion assigns
the exact next `L` ID, retires the former `P` ID, and rewrites all modeled
references under ADR 0011. Ordinary reads and round trips continue to preserve
broader valid IDs and legacy role-mismatched IDs from existing `.arg` files.
ADR 0009's explicit whole-document renumber remains the only operation that
compacts these labels.

The workspace allows a premise to be isolated. Once it becomes the target of a
support relation, focused mutations promote it to a lemma with the exact next
monotonic `L` ID.

Atomic batch input schema version 2 declares its complete new topology before
allocation. A new statement targeted by a batch derivation is therefore written
directly as a lemma with the next `L` ID rather than receiving and immediately
retiring a temporary `P` ID. References to new batch elements use caller keys;
references to existing workspace elements use exact durable IDs. The final
transaction must still satisfy this profile and serialize through the unchanged
`.arg` syntax.

## Inferences

Focused authoring creates:

```text
lemma[fact] L1:crossed-wall "The intruder crossed the garden wall."
  <- AND#E1(P1, P2, P3)
```

The clause asserts that the conjunction of all listed sources is sufficient
for the target.

Focused authoring creates only `AND`. Each clause has distinct sources and
one target. `AND(P1)` and `AND#E7(P1)` each declare a separate inference.
Use `derive --allow-single-source` or a batch derivation with
`"allow_single_source": true` only when one statement suffices or faithfully
represents the author's reasoning. Make missing bridges explicit. Adding
or replacing a source preserves the junctor ID. Removing a source must
leave at least two. Imported `OR` requires at least two distinct sources.

Reads give anonymous clauses stable local IDs. Canonical saves spell out
every label, including on historical single-source clauses. See
[ADR 0015](decisions/0015-single-source-inferences.md) for numbering and
ambiguous undercut references.

## Defeats

### Undermine a statement

```text
undermine CP1:rain-erased-prints ::T "Weather records show rain erased the returning footprints before the scene was documented." -> premise P2
```

### Undercut an inference

```text
undercut CP2:vehicle-pickup ::T "The gate log records a vehicle beside the wall during the relevant interval." -> inference E1:target L1
```

### Counterpoint of a counterpoint

```text
counterpoint CP3:no-vehicle-access ::T "A locked gate prevented vehicle access to the wall." -> counterpoint CP2
```

There is no distinct rejoinder model. A legacy `rejoinder` token may be accepted
as a parser alias, but the durable role and user-facing concept are
`counterpoint`.

Counterpoint chains may be arbitrarily deep but must be finite and acyclic.

### Contested inferences in a living workspace

An undercut challenges an authored sufficiency claim but does not delete or
rewrite the junctor it targets. Both may coexist while the reasoning is in
progress, including after a repaired replacement junctor has been added.

If the author concludes that the challenged inference is missing a premise or
is obsolete, repairing or removing it is preferred hygiene. Until that explicit
mutation, the challenged junctor remains valid workspace structure. Its
presence does not prevent saving. Fresh export preserves reachable defeats
and checks their effects on loop independence.

## Validation profiles

| Rule | Cludia | Concludia |
|---|---:|---:|
| Valid references and unique IDs | required | required |
| No dependency cycle through a defeat | required | required |
| Independent effective proof for loop uses | new and expanded SCCs | every SCC on fresh validation or export |
| Isolated statements | allowed | rejected |
| Multiple disconnected components | allowed | rejected |
| No conclusion | allowed | draft warning or rejection by importing context |
| Multiple conclusions | allowed | allowed when one root can be selected |
| Targetless lemmas | allowed | warning or mutation restriction |
| Premise targeted by support | focused mutation promotes role | rejected unless promoted |
| Counterpoint of a supported counterpoint | allowed | allowed |
| Direct challenge to a value premise | allowed | rejected |
| Authored T/F on sourced statement | compatibility warning; ignored by evaluation | compatibility warning; ignored by evaluation |

Opening either profile treats positive cycles as retained state. Ordinary
saves compare with the loaded graph. Check the full resulting loop when
adding or replacing a source, including in a batch. Losing grounds alone
requires no repair to save. See [ADR 0017](decisions/0017-grounded-support-loops.md).

## Effective truth

Effective truth is a calculated overlay rather than serialized cache state.
Cludia evaluates strong three-valued `AND`/`OR`, disjunction across alternative
justifications, and grounded counterpoint acceptance.
Accepted undermines force premise targets false; accepted undercuts disable the
identified inference edge. Evaluation outputs declare schema version 2 and mode
`grounded`.

Human presentation is role-aware and follows Concludia: premises and
counterpoints show literal `T/U/F`, while lemmas and conclusions show
`⊢/◇/⊬` for proven, possibly proven, and not proven. The corresponding JSON
field remains `effective_truth: "T"|"U"|"F"`. In particular, `⊬ P` means the
authored structure does not currently prove `P`; it does not prove `not P`.

On Top and Ledger reads, `!` (and JSON `challenged`) means that this grounded
overlay changed the statement's truth from the value obtained by propagating
support without defeats. The effect can originate anywhere upstream. Merely
having a direct counterpoint is insufficient when it is rebutted, inactive, or
does not change the result; direct defeat relations remain separately
inspectable.

A valid Concludia document should be a valid workspace. A valid workspace is
not necessarily a valid Concludia argument.

## Components

Component discovery treats support and defeat incidence as connection. This
keeps a counterpoint and its counterpoints-of-counterpoints with the reasoning
island they discuss.

The implementation must retain typed relations. A defeat connection must not
be mistaken for logical support, and logical support traversal must not follow
a defeat as if it were a premise.

## Round-trip requirements

Opening and saving without an explicit transforming operation must preserve:

- statement order, IDs, roles, kinds, truth, labels, slugs, and statement text;
- junctor IDs, connectors, source order, and targets;
- all defeat scopes and targets;
- recognized and unrecognized string metadata;
- ordinary Concludia documents that use constructs the focused workspace UX
  does not create.

Round trips without explicit normalization preserve legacy sourced truth tokens
even though evaluation ignores them.

Because exact trivia preservation such as comments or whitespace is not
supported, Cludia states its canonical rewrite behavior clearly and tests
semantic round-trip equivalence.

The initial Go implementation uses canonical rewrite behavior. It preserves all
modeled statements, metadata entries, source order, `AND` and `OR` junctors,
and defeat scopes, but normalizes whitespace, statement
role aliases, and reference spelling and does not preserve comments. It must
reject syntax it cannot represent instead of silently dropping it. Semantic
round-trip equivalence is covered by fixtures.
