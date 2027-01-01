# Conversational Workflow

## Interaction direction

The first product is designed for this direction:

```text
human <-> external LLM -> CLI -> `.arg` workspace
```

The user talks with an LLM that can inspect and operate the tool. The user need
not keep the visual graph open or manually translate every conversational
decision into file edits.

The inverse direction is deliberately excluded from v1:

```text
human -> tool -> embedded LLM provider
```

## Why embedded LLM integration was considered

Once the core loop was described, several possible built-in features suggested
themselves:

- `discover` could send the corpus to a model and propose compatible statement
  sets;
- `combine` could generate candidate conclusions;
- `audit` could search for missing premises or counterexamples;
- embeddings could retrieve relevant statements from a large corpus;
- a background process could surface new combinations as statements arrive;
- non-agent users could receive generative help without bringing their own LLM
  conversation.

Those could eventually be valuable. They are not needed to test the product's
central hypothesis, and embedding them early would add:

- API keys, providers, model selection, cost, and network behavior;
- privacy questions for potentially sensitive investigations;
- prompt and model output semantics inside the product contract;
- duplicated conversation UX when the user already has an agent;
- pressure to treat generated suggestions as tool results rather than
  proposals requiring judgment.

Therefore v1 keeps the tool deterministic and model-agnostic. The external LLM
is the generative layer.

## Core loop

### 1. Capture

Cludia captures truth-apt propositions, not questions or prompts. Questions stay
in conversation or adjacent notes until the human and agent can formulate a
proposition worth recording. The user may mention an observation, and the agent
may propose an atomic formulation:

> You said that the footprints stop at the garden wall. Shall I capture “The
> footprints terminate at the garden wall” as a true factual premise?

After approval:

```bash
cludia add case.arg \
  --text "The footprints terminate at the garden wall." \
  --json
```

Disconnected premises are accepted facts and values whose relevance is not yet
known. They are not hypotheses merely because they remain isolated. Keep
speculative hypotheses, rival explanations, and brainstorming in conversation
or adjacent notes until explicit recorded premises are intended to prove them.

An authored `T` records acceptance. Cludia does not verify the observation.
If the only established fact is that the porter reported seeing footprints,
capture “The porter reported seeing footprints at the garden wall.” The
footprints could have been absent even if the porter made that report.

Choose the kind according to the claim you are making. “The board adopted
this policy” records a decision (`--kind fact`). “We should adopt this
policy” states a judgment directly (`--kind value`). When deriving a
recommendation, state the principle that connects the facts to what
should happen. For example, “We should provide step-free access at every
public entrance” and “The library's north entrance is public” together
support “We should provide step-free access at the library's north
entrance.” Check that you accept the principle as broadly as written.

Truth `U` is for a proposition that belongs in the record but is genuinely
uncertain—for example, a previously accepted observation whose reliability is
now in doubt:

```bash
cludia add case.arg \
  --text "The porter accurately remembered the time of the delivery." \
  --truth U --json
```

Cludia does not assign confidence scores or probabilities. The human supplies
truth state only for leaf premises and leaf counterpoints. Cludia calculates
grounded effective truth for sourced statements and typed challenges without
persisting propagated values.

Use `cludia evaluate case.arg --json` for the complete versioned overlay.
Existing imported sourced statements with stored `T` or `F` are evaluated from
their sources and diagnosed until reviewed through `normalize-truth --dry-run`
and `--apply-token`.

For scripted or agent-driven capture, a generated ID becomes authoritative
only in the successful mutation result. An agent must not predict a sequence of
future IDs across independent mutations: a rejected add does not reserve its
candidate ID. Omit `--id` and read `statement.id` from each successful
`add --json` response before using it in a later command. If an explicit ID is
provided, focused authoring accepts it only when it is the role-appropriate
exact next canonical ID.

When several statements and their relationships are already known, prefer one
atomic schema 2 transaction over a sequence whose later references depend on
predicted allocations. For example, `installment.json` may contain:

```json
{
  "schema_version": 2,
  "statements": [
    {"key": "phase-status", "text": "The migration phase is complete."},
    {"key": "ticket-42061", "text": "42061 blocks the next phase."},
    {"key": "next-phase", "text": "The next migration phase cannot begin."}
  ],
  "derivations": [
    {
      "key": "phase-block",
      "sources": [{"key": "phase-status"}, {"key": "ticket-42061"}],
      "target": {"key": "next-phase"}
    }
  ],
  "defeats": []
}
```

Then preview or apply it with:

```bash
cludia add-batch case.arg --input installment.json --dry-run --json
cludia add-batch case.arg --input installment.json --json
```

The result returns final statement mappings, generated junctor mappings, and
defeats. `{"key":"..."}` references a new element in this transaction;
`{"id":"P17"}` references a durable element already in the workspace. Slugs
are intentionally not accepted as transaction references. If any entry or the
complete resulting graph is invalid, nothing is written and no generated ID is
consumed. Treat dry-run mappings as tentative and use the applied result later.

Because schema 2 sees the complete topology before allocating IDs, a new
derivation target is created directly as a lemma with an `L` ID. A
statement-only transaction uses the same schema with empty `derivations` and
`defeats` arrays.

Ordinary deletion leaves numeric gaps because Cludia does not reuse retired IDs
during focused authoring. When a user explicitly wants compact labels, first
review the complete mapping from `renumber --dry-run`; apply it only with the
returned state-bound token and review unknown external references afterward.

### 2. Inspect

The agent queries the file rather than asking the user to restate it:

```bash
cludia list case.arg --state isolated --json
cludia show case.arg footprints-at-wall --relations --json
cludia component case.arg footprints-at-wall --json
cludia top case.arg --challenged --limit 20 --offset 0 --json
cludia ledger case.arg finding --inference E12 --json
```

The default ledger includes every incoming justification at its root. When the
agent is auditing one exact sufficiency claim, `--inference` selects that root
junctor while preserving the complete support closure beneath its sources. It
does not rank, prefer, or persist the branch.

### 3. Propose

The agent performs generative reasoning in conversation:

> P1 and P2 suggest that the intruder crossed the wall, but they do not entail
> it: a vehicle could have collected the intruder there. A bridge premise would
> be that crossing the wall or retracing the path were the only physically
> possible exits. Do you accept that statement?

The LLM may have reached this proposal abductively. No inference mode needs to
appear in the CLI.

### 4. Audit

Use `cludia guidance` or `cludia guidance --json` to review each proposal
before writing it. The human and LLM ask:

- Can a reader understand each claim without looking up a workspace ID or slug?
- Could parts of a premise be challenged or cited separately?
- Does each time-bound claim say when it applies?
- Are all proposed source statements true as written?
- If all sources hold, can the target still be false?
- What hidden premise would that counterexample reveal?
- If we omit one source at a time, do the others still establish the target?
- Is the target merely a restatement?
- Does the target state just what follows, leaving the reasons in the ledger?
- Does it generalize beyond the cases the sources cover?
- Is there a material undermine or undercut worth preserving?

For example, “All blue tickets admit one guest” and “Ticket 17 is blue”
together establish “Ticket 17 admits one guest.” Suppose the ticket was
inspected directly. Adding “The usher described ticket 17 as blue” to that
same `AND` makes the proof depend on the usher's report. If the usher was
actually describing ticket 71, an accepted undermine of the report disables
that proof even though the first two premises still hold. Keep the report
as a separate observation.

Every source must be needed within the proposed inference. A separate
justification may independently prove the same target. Use one source
sparingly when the target follows from that statement alone or when
faithfully representing an author's inference. Never add filler, hide a
bridge or use a single source as a temporary shortcut. Request
`derive --allow-single-source` or set `"allow_single_source": true` on that
batch derivation. Check the returned ID before challenging or repairing it.
You can replace its sole source or add another. Removal must leave at least
two sources.

### 5. Persist

After approval:

```bash
cludia derive case.arg \
  --source P1 \
  --source P2 \
  --source P3 \
  --target-text "The intruder crossed the garden wall." \
  --json
```

The mutation result reports the new target, junctor, role changes, and component
changes. More than three sources remains valid but produces
`concludia_junctor_sources_many`, recommending intermediate lemmas while the
reasoning is still easy to factor. Batch derivations give the same warning, and
`add-source` emits it when crossing from three to four sources.

### 6. Challenge or repair

Defeats are semantic, not annotations. Before attaching one, ask what accepting
the counterpoint would do:

- require case-specific record information identifying an actual defect in the
  exact target;
- use an undermine only if it makes a premise false or materially out of scope;
- use an undercut only if the stated sources no longer suffice for that target;
- use a counterpoint of a counterpoint only if it defeats the earlier objection.

Bare possibility, an unsupported rival explanation, no direct eyewitness, or
residual uncertainty may be important without defeating the argument. Keep
such speculative material in conversation or an adjacent note. If a real,
case-specific objection remains:

```bash
cludia undercut case.arg E1 \
  --text "The gate log records a vehicle beside the wall during the relevant interval." \
  --json
```

If the objection merely exposes a missing premise, the preferred action is to
repair the inference rather than using a counterpoint to excuse it. The old
junctor and its undercut may remain while that work is in progress, or even
alongside a repaired replacement until the author explicitly removes it. This
is valid living-workspace state, not a save or export error.

For example, suppose `E1(P1, P2) -> C1` is undercut because a bridge premise is
missing. A repair can proceed in either of two explicit ways:

- add the bridge premise to `E1`, changing the sufficiency claim; or
- create `E2(P1, P2, P3) -> C1`, then remove `E1` when its history is no longer
  useful in the active workspace.

Until removal, `E1` still means that its sources were authored as sufficient;
the undercut records that this claim is contested or presently rejected. The
tool preserves both claims and does not decide which one is semantically right.

The `challenge` convenience command preserves those distinctions while routing
from the selected element. It undermines a premise, undercuts a junctor,
counterpoints a counterpoint, and undercuts the sole incoming junctor of a lemma
or conclusion. When a derived statement has multiple incoming junctors, the
caller must select one explicitly:

```bash
cludia challenge case.arg crossed-wall \
  --inference E1 \
  --text "The sources leave another physically possible exit." \
  --json
```

When one source of an `AND` junctor was selected incorrectly, replace it as one
atomic operation rather than temporarily adding a third source and then
removing the old one:

```bash
cludia replace-source case.arg E1 \
  --from wrong-source \
  --to corrected-source \
  --dry-run --json
```

The command preserves the source position, validates the complete result, and
writes nothing for duplicate sources, defeat feedback or inadmissible loops.

Before closing a loop, identify a proof of each inference that survives
withholding its own target. Preview source additions with `add-source
--dry-run` and related edits together with `add-batch --dry-run`.
After a challenge, inspect `evaluate --json` and the affected Ledger.
A circular use can coexist with a proven result. Follow `circular_sources`
to the missing independent evidence. For `unsupported_loop`, look for
lost external grounds before revising downstream statements. Keep genuine
objections visible. Restore support only when warranted, or explicitly
repair the inference. Run `root --json` again before transfer.

### 7. Export

When the structure is mature:

```bash
cludia export case.arg --root crossed-wall \
  --output crossed-wall.arg --json
```

The agent can then import the result into Concludia through its normal tools.

## Approval boundary

Read-only inspection is safe to perform autonomously during a conversation.
Semantic mutations should normally be proposed before persistence because:

- atomic wording matters;
- truth is supplied by the user, not inferred from model confidence;
- a junctor asserts sufficiency;
- deleting or repairing a relation may change a larger rooted structure.

Before changing statement text, the agent must distinguish reformulation from
material replacement. `edit --same-proposition` asserts continuity of one
proposition record. A materially different proposition receives a new ID and
each affected relation is audited explicitly. Slug refactoring is a separate
alias-only operation and must not be presented as a semantic edit. These rules
apply regardless of how the user organizes one or more workspaces.

For example, “The gate was locked at noon” and “The gate was locked at
midnight” can differ in truth. A later observation gets its own ID. Review
which inferences depend on the earlier time before changing any relations.

Before deleting a statement or inference with an attached counterpoint, remove
the counterpoint through `remove-counterpoint`; Cludia refuses to detach it
implicitly. Use `delete --dry-run --json` or the applicable relation-removal
dry run to inspect structural effects before the destructive mutation.

For a materially different proposition, first add and justify the new record.
Then use `replace` to plan only the relation changes that have been semantically
reviewed:

```bash
cludia replace case.arg old-finding --with corrected-finding \
  --retarget-source E7 \
  --remove-justification E3 \
  --delete-old --dry-run --json
```

The dry run reports all incident relations and returns a token only when the
plan is applicable. Apply by repeating the exact choices with
`--apply-token TOKEN`. Any intervening workspace change invalidates the token.
Unselected relations block deletion, the old record is retained by default,
and Cludia never assumes that all relations about the old proposition remain
valid for the new one.

The user may explicitly authorize broader mutation, but the tool itself should
remain transparent through dry-run and structured mutation results.

## Corpus-wide discovery

The initial CLI does not need a model-powered `discover` command. An external
agent can request the corpus or filtered candidates and reason over them.

As corpora grow, deterministic retrieval commands may be added without
embedding a model:

- full-text search;
- tags or user-defined collections, if later specified;
- components and isolated statements;
- statements sharing words or explicit references;
- recently added or unused statements;
- statements near a chosen rooted structure.

Only after dogfooding should the project decide whether embeddings or built-in
generation offer enough value to justify a new boundary.

## MCP

MCP is a later transport over the same domain operations. It must not introduce
a second data model or hidden mutations. The CLI remains sufficient for local
agent use and scripting.
