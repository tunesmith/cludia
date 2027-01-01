# Repository Guidance

## Required reading

Before changing behavior, read:

- `VISION.md`
- `SPEC.md`
- `docs/arg-workspace-profile.md`
- `docs/concludia-interoperability.md`
- the relevant ADRs under `docs/decisions/`

Treat those documents as authoritative for product intent. If code and the
specification disagree, report the discrepancy and resolve it explicitly; do
not silently redefine the format or semantics in implementation.

## Product invariants

- The product is local, file-first, and conversation-friendly.
- Disconnected components and isolated statements are valid workspace state.
- Every inference has its own durable junctor ID, distinct sources and one
  target. Identical clauses can have independent undercuts.
- Author `AND` as an entailment-style sufficiency claim. Use one source
  sparingly, only when it suffices alone or faithfully represents an author's
  inference. Never hide a bridge or use one source as a temporary shortcut.
  Use `derive --allow-single-source` or `allow_single_source: true` on that
  batch derivation. Adding or replacing a source preserves identity. Removing
  a source must leave at least two.
- Preserve imported `OR` junctors with at least two sources. Read historical
  anonymous `AND(P1)` as an inference under ADR 0015.
- Undermines, undercuts, and counterpoints of counterpoints are first-class.
- An undercut does not retract its junctor. Contested or obsolete junctors may
  remain until explicit repair or removal; this is valid living-workspace state
  and does not by itself block saving or rooted export.
- Do not add confidence scores, weights, probabilities, or Bayesian machinery.
- Persist authored truth only on leaf premises and leaf counterpoints. Calculate
  versioned grounded effective truth from support and defeat structure; never
  store propagated truth as cache state.
- Do not embed LLM calls or credentials in v1. External agents use the CLI or
  MCP.
- `.arg` scriptable JSON and file compatibility are public interfaces.
- Mutations must preserve structural validity and save atomically.
- Statement IDs are durable proposition-record identities. Use text editing only
  when explicitly asserting the same proposition; materially different claims
  receive new IDs and relation-by-relation review.
- Focused premise-to-lemma promotion is the role-consistent identity exception:
  allocate the exact next `L` ID, retire the prior `P` ID, rewrite modeled
  references atomically, and report the mapping plus external-reference warning.
- Focused P/L/C/CP and inference allocation is monotonic. E (Ergo) and J
  share one next number. Start new workspaces with E. Keep recorded prefixes and
  metadata-free J behavior until reviewed `convert-ergo` conversion. Resolve
  full labels exactly, including E7 alongside J7. Preserve historical anonymous
  numbering under ADRs 0015 and 0018. Deletion leaves gaps. Only the
  state-bound whole-document `renumber` operation may compact IDs.
- Keep actual conversion pairs in guarded v2 E counters only while live.
  Prune deleted identities and warn on renumbered ones. Never infer pairs
  from suffixes. Use the surviving `inferenceRenames` in a no-change
  `convert-ergo --dry-run --json` preview and filter by slice and destination.
- Slugs are optional mutable aliases, not identity. Keep only the current slug
  and warn about external references outside the checked scope.
- Resolve exact durable IDs before statement slugs. Preserve imported slug/ID
  collisions with a warning, but do not create new collisions through focused
  authoring.
- Identity guidance must remain use-case neutral; do not assume users maintain
  any fixed number or arrangement of workspace files.
- Follow ADR 0017 for grounded support. Reject all defeat feedback.
  Retain existing positive loops with proof warnings. For new or expanded
  loops check every inference in each affected SCC against final effective
  proof with its own target withheld. Fresh imports check every loop.
  Never use proof warnings as the challenge marker.
- Rooted export must include every upstream justification and attached defeat
  chain, then pass the Concludia validation profile.
- Do not couple this format to Dagim's `# dagim v1` format.

## Working from a checkout

- Installation should not be necessary. Use `go run ./cmd/cludia ...` or build
  the ignored local executable with `go build -o bin/cludia ./cmd/cludia`.
- `personal/` contains ignored local inquiry data and must not be committed.
- `dogfood/` contains tracked Cludia reasoning and Dagim planning artifacts;
  mutate them through their CLIs rather than editing their file syntax directly.
- Prefer `--json` when the tool is being used by a script or agent.
- Evaluate behavior through the CLI rather than editing `.arg` fixtures by hand
  unless the task is specifically about parsing or serialization.
- Preserve unrelated work and never stage or commit unless explicitly asked.

## Validation

Once implementation exists, ordinary changes must run:

```bash
go test ./...
go vet ./...
go build ./cmd/...
```

After completing a usable CLI slice, also build `bin/cludia` for local
dogfooding.

Format changes must also run compatibility and round-trip fixtures for:

- disconnected workspace files;
- normal Concludia `.arg` files;
- `OR`, anonymous and labeled `AND`, and legacy undercut identity;
- undermines, undercuts, and recursive counterpoints;
- rooted Concludia export;
- grounded loops, retained losses, defeat cycles and atomic-write failures;
- versioned JSON contract output.

## Change discipline

- Human command names and JSON schemas may evolve during 1.x, but semantic
  operations and `.arg` compatibility behavior require tests, schema-version
  discipline, release notes, and documentation.
- Add or update an ADR for changes to profiles, topology, defeat semantics,
  LLM boundaries, or CLI/web parity.
- Keep the domain core independent of CLI, MCP, and web presentation layers.
- A visual UI must call the same durable operations as the CLI.
- CLI, TUI, MCP, and web presentation layers must not edit document fields or
  relation slices directly; durable semantics belong to shared clone-returning
  operations and shared validate-before-persist orchestration.
