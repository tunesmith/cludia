# ADR 0008: Add read-only terminal navigation before graphical UI work

- Status: Accepted
- Amended by [ADR 0015](0015-single-source-inferences.md) for inference identity.
- Date: 2026-08-26
- Amended: 2026-08-31 for role-aware proof status
- Amended: 2026-10-01 for interactive statement search
- Partial supersession: ADR 0010 later adds focused durable Top reordering while
  retaining this ADR's navigation model and deferral of general TUI authoring.
- Challenge-marker supersession: ADR 0014's grounded evaluation replaces this
  ADR's direct-attachment marker with propagated counterpoint impact.
- Layout refinement: 2026-08-30 (display-cell wrapping, dimension safety, and
  viewport-sized page movement)

## Context

ADR 0001 deliberately placed the CLI and data file before any visual interface
because the core capture, inference, challenge, and repair loop had not yet been
dogfooded. Subsequent Codex and Claude investigations validated that loop and
repeatedly reconstructed two exact textual views: statements with no outgoing
support target, and a topologically ordered derivation to a selected statement.

Generated graphical views were useful for visual-language exploration but
either invented edge topology or required fragile manual layout. Full-text
terminal lists and derivation ledgers communicated the same graph structure
reliably. Dagim also demonstrates that a terminal list/detail navigator can
remain useful while an external agent edits the underlying file.

The connected argument supporting this decision is
[0008-read-only-terminal-navigation.arg](0008-read-only-terminal-navigation.arg).

## Decision

- `cludia FILE` opens a read-only terminal navigator; named subcommands retain
  precedence.
- The TUI contains Top, Statement Detail, Derivation Ledger, and statement
  Search views.
- `/` opens live case-insensitive substring search over all statement IDs,
  slugs, and text using the same query as CLI search. Exact references preselect
  their statement through the shared ID-before-slug resolver; result order
  remains document order. Enter opens ordinary Statement Detail, and Escape
  restores the search query, selection, and viewport before returning to the
  originating view. Printable keys enter query text while search is active.
  Search introduces no durable state or JSON contract change.
- Top lists non-counterpoint statements with no outgoing support in document
  order, with longest support depth and a compact challenge marker.
- Statement text is complete at usable widths and wraps by grapheme-aware
  terminal display cells; list and ledger views do not summarize it.
- A final render boundary prevents any output line or view from exceeding the
  terminal dimensions. At dimensions too small to display a grapheme or normal
  chrome, fitting takes precedence over completeness.
- PgUp and PgDn move according to rendered viewport rows rather than a fixed
  logical-item count and retain the edge-only selection-reveal behavior.
- Statement Detail exposes distinct justifications, their undercuts, direct
  statement challenges, recursive counterpoints, and downstream uses.
- The ledger is rooted at one statement and displays stable topological order
  with label, full statement text and `AND#J1(...)` or `OR#J2(...)` notation.
  Show junctor IDs to distinguish identical alternatives.
- CLI ledger reads may explicitly select one incoming root junctor by ID. This
  narrows only the root branch, retains complete support below its sources, and
  does not alter the default complete Ledger or the TUI.
- `cludia top` and `cludia ledger` expose the same deterministic read models in
  human and versioned JSON form for agent and interface parity.
- The TUI automatically follows valid external file changes, preserves
  selection by durable statement ID when possible, and retains the last valid
  in-memory document when an external change is invalid.
- The first TUI is strictly read-only and introduces no mutation semantics,
  autosave, undo history, graphical map, or embedded LLM.

## Consequences

- ADR 0001's CLI-first sequencing remains satisfied; dogfooding now supplies
  the interaction evidence that was previously missing.
- Exact textual navigation precedes graphical web work without replacing the
  CLI or JSON integration surface.
- Top and ledger semantics live in the domain query layer rather than Bubble
  Tea presentation code.
- The original direct-attachment challenge marker is superseded by ADR 0014.
  `!` now means grounded counterpoints changed the statement's propagated truth,
  possibly through a challenge elsewhere in its upstream derivation. Direct
  challenges remain explicit in Statement Detail and typed relation output.
- Top, Detail, and Ledger present premise/counterpoint truth as `T/U/F` and
  lemma/conclusion provability as `⊢/◇/⊬`. The compact value column remains
  fixed-width and centers both its `∴` header and truth/proof values so mixed
  roles align without implying that every value is literal truth. Detail uses
  the same centered width beside variable-length labels.
- A status value receives warning color under the exact same material grounded
  defeat condition as `!`. Selection style wins for a selected row; the marker
  preserves contestation in monochrome and while selected.
- Isolated-only browsing, challenge-only browsing, copy/export, and all
  TUI mutations remain deferred until the three-view navigator is dogfooded.

## Alternatives considered

- Continue with guidance-only agent summaries: workable, but repeated manual
  reconstruction lacks a stable human navigation surface and exact query
  contract.
- Build a graphical renderer first: offers spatial overview but introduces
  layout and topology-presentation risk before simpler textual navigation is
  tested.
- Add TUI mutation authoring immediately: rejected because read-only navigation
  can be evaluated independently and all durable mutations already exist in the
  CLI.
