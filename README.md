# Cludia

`Cludia` is the project and repository name, and `cludia` is the command-line
binary. Version 1.0 uses `profile="cludia"` for its permissive inquiry profile.

Cludia is a local, file-first reasoning workbench for growing disconnected
observations into explicit arguments.

The central workflow is premise-up:

1. Capture accepted factual and value propositions. Use truth `U` only when a
   recorded proposition is genuinely uncertain; keep speculative hypotheses
   and brainstorming in conversation or adjacent notes.
2. Accumulate them without requiring one connected graph or a conclusion.
3. Select statements that may work together.
4. Propose a new conclusion or lemma.
5. Record an inference only when the stated sources suffice for the target
   or when faithfully representing an author’s reasoning.
6. Record material challenges as undermines or undercuts.
7. Export the entire rooted structure around a mature conclusion as a
   Concludia argument.

Cludia 1.0 is intentionally a Go CLI operating on a readable
`.arg` file. An external LLM may use the JSON CLI during a conversation, but
the tool does not call an LLM itself. A local web interface is planned only
after conversational dogfooding identifies the right visual operations.

## Status

The Go CLI implements the v1 file workflow, including capture and editing,
inspection and search, derivation and repair, defeat authoring, lifecycle
operations, validation, and rooted Concludia export. A terminal navigator
adds deterministic Top, Statement
Detail, and Derivation Ledger views over the same query layer, plus focused
durable Top reordering. The project remains under active conversational
dogfooding after its first stable source release.

The executable's exit-status, stdout/stderr, structured-failure, collection,
and mutation-timing guarantees are documented in
[docs/cli-json.md](docs/cli-json.md).

Cludia 1.x guarantees file compatibility: it continues reading prior Cludia
`.arg` files and supported ordinary Concludia `.arg` files without silent loss.
Human CLI text, flags, and JSON response shapes may evolve during 1.x.
Incompatible JSON changes receive a schema-version bump and release-note
disclosure. Graph results from `list`, `component` and `root` use schema 3
and put every inference in `junctors`. Other CLI responses and batch input
use schema 2. Evaluation uses schema 2.

Use Concludia 0.76.0 or later for Ergo imports and label comparison.
Use explicit inference labels for interchange. Earlier Cludia versions
through 1.3.0 cannot read labeled single-source clauses.

The principal decisions are:

- CLI and data file before a visual interface.
- Keep every durable mutation in clone-returning shared operations, with CLI
  files limited to parsing, presentation, and persistence decisions.
- Reuse Concludia's `.arg` syntax with a relaxed workspace validation profile.
- Allow disconnected and isolated statements in a workspace.
- Author `AND` inferences with one or more distinct sources and one target.
- Preserve imported `OR` inferences with two or more sources and all defeats.
- Include undermines, undercuts, and recursively chained counterpoints in v1.
- Preserve contested or obsolete junctors until an explicit repair or removal;
  their presence is valid in a living workspace and does not block export.
- Allocate canonical statement and junctor IDs monotonically, preserve deletion
  gaps, and compact them only through an explicit reviewed whole-document
  renumber.
- Reidentify an existing `P` target with the next `L` ID when derivation
  promotes it to a lemma, rewriting modeled references and reporting the
  mapping.
- Use statement sequence as one durable general order, with proof dependencies
  constraining Ledger presentation.
- Keep abductive discovery in the human/LLM conversation while persisting only
  asserted entailment-style inferences.
- Store truth only on leaf premises/counterpoints and calculate grounded
  three-valued effective truth across support and defeat structure.
- Do not add probabilistic scores, evidence weights, or Bayesian machinery.

## Illustrative session

```bash
cludia add case.arg --text "The footprints terminate at the garden wall."
cludia list case.arg --state isolated --json
cludia evaluate case.arg --json
cludia derive case.arg \
  --source footprints-at-wall \
  --source no-returning-prints \
  --target-text "The intruder crossed the garden wall."
cludia undercut case.arg E1 \
  --text "The gate log records a vehicle beside the wall during the relevant interval."
cludia challenge case.arg crossed-wall \
  --text "The stated inference omits the recorded vehicle access."
cludia export case.arg --root crossed-wall --output crossed-wall.arg
```

The expected human workflow is conversational: an LLM reads the corpus through
`--json`, proposes a conclusion and audits missing premises in conversation,
then performs a mutation only after the user approves it.

Open a workspace in the terminal navigator:

```bash
cludia case.arg
```

The default Top view lists non-counterpoint statements with no outgoing support
in document order, with longest support depth. Premises show literal `T/U/F`;
lemmas and conclusions show `⊢/◇/⊬` for proven, possibly proven, and not
proven. Truth/proof values are centered in the fixed-width column beneath a
centered `∴` header. `!` means
grounded counterpoints changed the statement's effective status somewhere in
its upstream derivation; rebutted or outcome-neutral counterpoints do not
produce it. The TUI gives the value the same warning color under that exact
condition. Selection styling takes precedence, while `!` keeps contestation
visible without color.
Its title shows the selected row as `current of total` for a quick sense of place.
All statement text wraps without truncation. Enter follows the selected
statement into exact justification, challenge, and downstream-use detail; `f`
opens the complete support ledger to that statement. `j/k` selects rows;
capital `J/K` in Top moves the highlighted statement down/up in durable general
document order. Escape returns to the previous view, and `t` jumps directly to
Top while preserving your place; pressing `t` while already in Top selects the
first statement and scrolls to the beginning. Valid external CLI or agent changes
reload automatically; invalid contents
leave the last valid in-memory view intact. A stale reorder is refused when an
external change has altered the displayed Top adjacency.

Press `/` from any navigation view to search all statements by ID, slug, or
text, including premises and counterpoints absent from Top. Matches update as
you type using case-insensitive substring search. An exact reference preselects
its statement, with durable IDs taking precedence over slugs; other matches
remain in document order. Use Up/Down or PgUp/PgDn to select a result and Enter
to open its Statement Detail and relationships. Escape returns to the search
with its query and selection intact; Escape again restores the originating view.
While searching, printable keys (including `q`, `t`, and `j/k`) enter text.
Left/Right and Home/End move the input cursor, Backspace/Delete edit the query,
Ctrl+U clears it, and Ctrl+C quits.

## Installation

Install the current release with Homebrew:

```bash
brew install tunesmith/tap/cludia
cludia version
```

Or install the tagged source with Go 1.26.4 or newer:

```bash
go install github.com/tunesmith/cludia/cmd/cludia@v1.7.0
cludia version
```

From a source checkout:

```bash
go test ./...
go build -o bin/cludia ./cmd/cludia
bin/cludia version
```

`go install` writes to `GOBIN`, or to `$(go env GOPATH)/bin` when `GOBIN` is
unset. That directory must be on `PATH`. The checked-in candidate reports `cludia v1.7.0`.

## When a proof returns to an earlier result

Suppose A and B are equivalent and each already has its own independent
proof. You can record A → B and B → A. If an objection defeats B’s original
proof, A still establishes B. The use of B to prove A now depends on A
itself. Ledger shows both as `⊢` and marks that returning inference
`circular`. If A loses its ground too, both show `◇` and `unsupported_loop`.

Use `cludia evaluate --json FILE` for witnesses and `cludia root --json FILE ID`
for fresh export eligibility. Existing arguments remain editable. New or
expanded loops require every participating inference to stand without its
own target. Dependencies through defeats are always rejected. Use the
Concludia journal backend (0.74.0 or later) for grounded loops.
See [the decision and worked example](docs/decisions/0017-grounded-support-loops.md).

## Development

Installation is unnecessary. Validate the supplied workspace from a checkout:

```bash
go build -o bin/cludia ./cmd/cludia

bin/cludia validate examples/broken-window-workspace.arg
bin/cludia validate examples/broken-window-workspace.arg --json
bin/cludia validate examples/broken-window-conclusion.arg \
  --profile concludia
```

`bin/` is ignored and intended for local builds. To begin a workspace and add
more disconnected premises:

```bash
bin/cludia init inquiry.arg \
  --title "How should people work with Cludia?" \
  --text "Marlow completed Cludia's first implementation milestone."

bin/cludia add inquiry.arg \
  --text "Cludia supports direct CLI use and conversational agent use."

bin/cludia add-batch inquiry.arg --input statements.json --dry-run --json
bin/cludia add-batch --example

bin/cludia edit inquiry.arg P1 \
  --text "Marlow completed Cludia's first format-core milestone." \
  --same-proposition \
  --truth T \
  --kind fact

bin/cludia rename-slug inquiry.arg P1 --from-text
bin/cludia guidance --json

bin/cludia delete inquiry.arg P3 --dry-run

bin/cludia replace inquiry.arg L1 --with L2 \
  --retarget-source E2 \
  --remove-justification E1 \
  --delete-old --dry-run --json

bin/cludia renumber inquiry.arg --dry-run --json
bin/cludia renumber inquiry.arg --apply-token REVIEWED_TOKEN --json
bin/cludia normalize-truth inquiry.arg --dry-run --json

bin/cludia move-statement inquiry.arg L2 --before L1 --json

bin/cludia derive inquiry.arg \
  --source P1 \
  --source P2 \
  --target-text "Cludia's first two implementation increments are complete."

bin/cludia add-source inquiry.arg E1 --source P3
bin/cludia replace-source inquiry.arg E1 --from P2 --to P3 --dry-run
bin/cludia remove-source inquiry.arg E1 --source P3 --dry-run
bin/cludia remove-junctor inquiry.arg E1 --dry-run

bin/cludia undermine inquiry.arg P1 --text "The custody log shows the observation was attributed to the wrong item."
bin/cludia undercut inquiry.arg E1 --text "The documented exception applies here but is absent from the sources."
bin/cludia challenge inquiry.arg L1 --inference E1 --text "The sources omit the recorded exception required for this target."
bin/cludia counterpoint inquiry.arg CP1 --text "The challenge is answered by later evidence."
bin/cludia remove-counterpoint inquiry.arg CP2 --dry-run

bin/cludia root inquiry.arg L1 --json
bin/cludia export inquiry.arg --root L1 --output conclusion.arg \
  --id conclusion-id --title "Published conclusion" --json

bin/cludia list inquiry.arg --state isolated
bin/cludia top inquiry.arg --challenged --limit 20 --offset 0 --json
bin/cludia ledger inquiry.arg L1 --json
bin/cludia ledger inquiry.arg L1 --inference E1 --json
bin/cludia show inquiry.arg P1 --relations
bin/cludia components inquiry.arg
bin/cludia component inquiry.arg P1 --json
bin/cludia search inquiry.arg "implementation milestone" --json
```

Every command shown above also supports `--json`. `init` refuses to overwrite
an existing file, and `add` validates the complete result before saving it
atomically.

Components are computed views rather than durable objects. `components` lists
every reasoning island in deterministic document order; `component` returns the
complete typed island containing a statement, statement slug, or junctor.
Support and defeat incidence both connect elements for grouping without
conflating their logical meanings.

`search` performs a case-insensitive substring match over statement IDs, slugs,
and text. Results preserve document order and report which fields matched.

`top` lists non-counterpoint statements with no outgoing support in document
order, including longest upstream support depth and propagated counterpoint
impact. Its `challenged` field and `!` marker mean that grounded defeats changed
the statement's base propagated truth. It accepts
`--challenged`, `--limit`, and `--offset` for ordered summary reads; these do not
alter `root`, whose contract remains the complete rooted structure. `ledger`
shows the complete support derivation to a selected statement in stable,
proof-local order. Sources precede targets across strongly connected groups.
Within a group, rows follow document order with the requested root last.
Depth counts links between groups. Search can reach a loop with no Top row. Their human output preserves full statement text and their versioned
JSON is the shared read model for agents and the TUI.

`ledger --inference E1` narrows only the selected root statement to that exact
incoming junctor; each source still brings its complete upstream support. The
operation is a read-only branch view, not a persisted preferred proof. An
accepted undercut appears as `[undercut]`. If hidden root-level justifications
change the root's overall proof status, the value receives a compact `*` and a
footnote; the fixed-width `∴` column keeps statement and derivation columns
aligned. The TUI continues to use the default complete ledger.

`move-statement` moves one statement immediately before or after another in the
single durable general order. It accepts IDs or slugs, changes no identity or
relation, and validates and saves atomically. This order also influences search,
components, rooted export, and later reviewed `renumber` mappings.

`add-batch` schema 2 atomically creates new statements, focused `AND`
derivations, and typed defeats. New elements refer to one another by caller key;
relations may also name pre-existing durable IDs. The relation collections may
be empty for a statement-only transaction.
The result returns every statement key with its final role-consistent statement,
every derivation key with its generated junctor, and every created defeat. Any
invalid field, reference, relation, cycle, or final graph rejects the complete
transaction without writing or consuming IDs. Run `add-batch --help` to see the
contract or `add-batch --example` to print a complete transaction.

Schema 2 deliberately distinguishes `{"key":"finding"}` from
`{"id":"P17"}`. Keys name new elements in the same transaction; IDs name
elements that existed before it. Slugs and tentative generated IDs are not
relation references. A new statement targeted by a derivation receives its
final `L` ID directly rather than being created and immediately promoted from a
temporary `P` ID.

When a batch or `derive` creates an `AND` junctor with more than three sources,
the successful receipt warns that intermediate lemmas may improve clarity.
`add-source` gives the same advisory when it crosses from three to four. Large
junctors remain valid, and normal workspace reads do not repeat the warning.

Focused creation assigns role-appropriate canonical IDs from the exact next
values stored in `cludia-next-ids`. Automatic IDs increase monotonically;
deletion leaves gaps, and failed mutations or dry runs consume nothing. An
explicit ID is accepted only when it equals the relevant exact next value.
Existing custom IDs remain readable and survive ordinary round trips, but new
focused authoring does not create them.

Exact durable IDs take precedence over mutable statement slugs in every
unqualified reference. Imported slug/ID collisions remain readable with a
warning; focused authoring refuses to create new collisions.

When `derive --target` first justifies an existing premise, Cludia promotes it
with the next `L` ID, retires its former `P` ID, and atomically rewrites modeled
references. Structured output reports `previous_id` and `current_id`; external
references remain outside the checked scope. Use `derive --target-text` to
create a new lemma directly with an `L` ID.

### Single-source inferences

If P1 says “The archive holds exactly four letters,” it suffices for “The
archive holds at least three letters.” To record that specific claim, run

```bash
bin/cludia derive inquiry.arg --source P1 --allow-single-source \
  --target-text "The archive holds at least three letters."
```

Use one source sparingly, when it alone suffices or to represent an
author's reasoning faithfully. Never conceal a missing premise or use a
temporary link during repair. In a schema 2 batch, set
`"allow_single_source": true` on each such derivation.

Both `AND(P1)` and `AND#E7(P1)` create identified inferences. The CLI and
TUI show IDs even when the sources and target match. A successful save
writes explicit labels. See [ADR 0015](docs/decisions/0015-single-source-inferences.md)
for how historical undercuts keep their targets.

Inference IDs can start with E (Ergo) or J. Use the exact ID shown by
Cludia, for example `cludia ledger inquiry.arg L1 --inference E7`.
E7 and J7 can coexist with different objections. New workspaces use E.
Existing files retain their counter prefix and gaps. Files without counters
keep allocating J until you convert them.

### Convert an existing workspace to Ergo

Use a copy for rehearsal. Keep the original file and review the entire
mapping, warnings and next counter before applying the token.

```sh
bin/cludia convert-ergo case.arg --dry-run --json > preview.json
cat preview.json
bin/cludia convert-ergo case.arg --apply-token "$(jq -r .plan_token preview.json)" --json
```

**Upgrade all workspace editors before converting.** Actual conversions
require Cludia 1.7.0 or later. Cludia 1.6.0 rejects these
files. New E-native workspaces stay on v1. Keep a backup for rollback.

J42 becomes E42. The operation updates scoped objections, leaves prose
alone and preserves deletion gaps. It uses the normal canonical save,
which drops comments and normalizes formatting. Any file edit requires
a fresh preview. If E42 is already taken, review the two identities
separately. Never merge them based on matching sources or suffixes.
Use [Concludia 0.76.0 or later](docs/concludia-interoperability.md)
for synchronization. Rerun the preview after later edits. Its
`inferenceRenames` contains every surviving conversion, while
`proposed_renames` shows only this operation's changes. Deletion prunes
pairs. Renumbering warns before dropping pairs for moved IDs. See
[the file contract](docs/arg-workspace-profile.md#conversion-history).

### Repair and challenges

Focused inference repair uses `add-source`, `replace-source`, `remove-source`,
and `remove-junctor`. Source editing applies only to `AND`. You can add to or
replace a sole source in place. Removing a source must leave at least two
distinct sources. Create a separate inference to make a new one-source
claim. Source and junctor removal commands support `--dry-run`;
junctor removal refuses to orphan an attached inference undercut.

Defeat authoring uses `undermine` for premise scope, `undercut` for a specific
junctor and target, and `counterpoint` for a counterpoint of a counterpoint.
`challenge` routes to those same semantics from a premise, junctor,
counterpoint, or derived statement. It selects a derived statement's sole
incoming junctor and requires `--inference` when multiple justifications exist.

A defeat is not a caution label. If its counterpoint is accepted by grounded
evaluation, it changes effective truth: an undermine falsifies its premise and
an undercut disables its exact inference edge. Use one only when accepting the
case-specific counterpoint really has that consequence for the exact target.
Bare possibility, unsupported rival explanations, absence of direct proof, or
residual uncertainty is not automatically a defeat; keep speculative material
in conversation or adjacent notes. `cludia guidance` exposes the same contract
in human and structured form.

`remove-counterpoint` is leaf-first, supports `--dry-run`, and refuses to remove
a statement that still has dependent counterpoints or support relations.

Text-changing `edit` requires `--same-proposition` and reports that declared
identity-continuity intent; truth- and kind-only edits do not require it.
`rename-slug` can explicitly rename, regenerate, or clear the optional current
slug while preserving ID and relations. `guidance` distinguishes accepted but
disconnected facts and values from speculative hypotheses, reserves
`--truth U` for genuinely uncertain recorded propositions, and keeps questions
and brainstorming in conversation or adjacent notes. It
also exposes the use-case-neutral identity and replacement contract in human or
versioned JSON form. Its
scripted-authoring guidance requires callers to consume the returned
`statement.id` instead of predicting allocations across mutations; any
explicit ID must equal the exact next canonical value. Its deletion guidance
explains counterpoint-removal preconditions.

Use `cludia guidance` before writing a statement or linking premises.
Its authoring review asks whether each claim stands on its own and whether
the sources could all hold while the target fails. For a new `AND` inference,
include only sources needed for that particular argument. Keep corroboration
separate so an objection to it cannot disable an otherwise sufficient proof.

An authored `T` records acceptance. Cludia does not independently verify
the claim. For example, accepting that a porter reported a delivery leaves
open whether the delivery happened. Choose the kind by what you assert.
“The board adopted this policy” is a fact about a decision. “We should
adopt this policy” states a value judgment directly. Scripts can read the
same advice by topic in `guidance --json` under `authoring_review`.

`delete` supports `--dry-run`, removes all incident relations rather than
silently changing an inference's sources, reports component changes and newly
isolated statements, delegates counterpoint deletion to `remove-counterpoint`,
and refuses to detach any counterpoint targeting the statement or an incident
junctor.

Material statement replacement is a two-phase `replace` operation between two
existing non-counterpoint records. The caller explicitly selects every
downstream `AND` source retarget, old incoming justification removal, recognized
root update, and old-record deletion. A dry run reports all incident relations,
affected defeats, blockers, and component changes and returns a plan token.
Application repeats the same choices with `--apply-token`; any intervening
workspace or choice change makes the token stale. The old statement remains by
default, and there is no retarget-all mode.

`renumber` is the sole numbering reset. Its dry run reports every statement and
junctor old-to-new mapping, root-metadata effects, resulting next-ID state, and
a token bound to the current file. Applying that token rewrites all modeled
references atomically and warns that references in Markdown, scripts, other
workspaces, prior exports, or published graphs remain outside Cludia's checked
scope. Slugs and non-identity content are preserved. The TUI has no renumber
hotkey.

`root` computes the complete upstream support closure and attached recursive
defeat chains for a selected non-counterpoint statement, reconciles roles, and
reports whether the result passes the strict Concludia profile. `export` writes
that artifact atomically only when strict validation succeeds and refuses to
overwrite an existing output file.

Cludia preserves a counterpoint's own reasoning when another
counterpoint challenges it. Concludia servers through 0.73.4 still
reject this combination on import. Direct challenges to value premises
remain local to Cludia. See [interoperability](docs/concludia-interoperability.md).

Local dogfooding workspaces may live under the ignored `personal/` directory so
private inquiry data is not committed accidentally.

Tracked project dogfooding artifacts live under `dogfood/`, including the
forward-looking Cludia discovery workspace and Ninth Room playtests.

The `check` command is an alias for `validate`. A file declaring
`meta profile="cludia"` selects the permissive Cludia profile by default;
otherwise validation defaults to the Concludia profile. Legacy files declaring
`profile="workspace"` remain readable and are rewritten to `profile="cludia"`
on their next successful durable save. Reads and failed operations never
rewrite them. `--profile` accepts `cludia` or `concludia`.

New Cludia files omit graph artifact `meta version`. If that optional metadata
is imported or explicitly authored, Cludia preserves it. It is a revision of
the graph artifact used by Concludia—not Cludia's software version and not a
version of the `.arg` syntax.

## Documents

- [VISION.md](VISION.md) explains the product motivation and philosophy.
- [SPEC.md](SPEC.md) defines the normative v1 behavior.
- [ROADMAP.md](ROADMAP.md) tracks forward-looking post-1.0 work.
- [CHANGELOG.md](CHANGELOG.md) records release changes and compatibility notes.
- [docs/arg-workspace-profile.md](docs/arg-workspace-profile.md) defines the
  implemented `.arg` Cludia profile.
- [docs/concludia-interoperability.md](docs/concludia-interoperability.md)
  specifies rooted export and round-trip behavior.
- [docs/conversational-workflow.md](docs/conversational-workflow.md) describes
  human/LLM/CLI collaboration.
- [docs/prior-art.md](docs/prior-art.md) records relevant systems and lessons.
- [docs/open-questions.md](docs/open-questions.md) tracks intentionally deferred
  choices.
- [docs/releasing.md](docs/releasing.md) defines the release and Homebrew
  publication procedure.
- [docs/decisions/](docs/decisions/) contains architectural decision records.
- [examples/](examples/) contains a disconnected workspace and its exported
  Concludia closure.
- [dogfood/](dogfood/) contains tracked reasoning and implementation-planning
  artifacts maintained through the Cludia and Dagim CLIs.
- [docs/use-cases/](docs/use-cases/) records optional workflow patterns without
  turning them into required format profiles or agent assumptions.

## Relationship to neighboring projects

Cludia borrows Dagim's local-file durability, stable IDs, atomic mutations,
fast CLI, and scriptable JSON. It does not reuse Dagim's format or completion
semantics.

Cludia borrows Concludia's statements, junctors, logical-force discipline, and
defeat model. Its workspace topology is more permissive: disconnected and
unfinished structures are normal rather than import errors.

## License

Cludia is licensed under
[GPL-3.0-or-later](LICENSE). The license covers the entire repository,
including code, documentation, examples, dogfood reasoning, playtests, and the
Ninth Room mystery content. Copyright 2026 KeenWorks.

Compatibility with the `.arg` format and Concludia does not license Concludia
source code or branding and does not imply that Concludia is part of this
GPL-covered program. See [CONTRIBUTING.md](CONTRIBUTING.md) for the current
contribution policy.
