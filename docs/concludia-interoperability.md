# Concludia Interoperability

## Goal

A workspace is a permissive environment for inquiry. Concludia is the target
modality for a rooted argument suitable for publication and contestation.

The boundary is explicit export:

```text
workspace + selected root -> complete rooted structure -> Concludia `.arg`
```

The whole workspace is not implicitly uploaded or imported.

## Grounded loops and fresh transfer

Cludia 1.5 targets the Concludia journal semantics introduced in 0.74.0
and checked against 0.74.3. The actor backend rejects positive cycles.
Opening or saving an existing file preserves even an unsupported loop.
A schema 3 list or component is a snapshot, without a fresh-import promise.
Use `root --json` to inspect the complete upstream closure including the
return path and all attached replies. Check `exportable` before transfer.
Strict validation and `export` require independent effective proof for
each participating junctor. A defeated use in a loop blocks fresh admission
even if its target has another proof. A failure leaves both files untouched.
No file syntax or graph envelope changes are needed. See
[ADR 0017](decisions/0017-grounded-support-loops.md).

## Reading Concludia files

The tool must open an ordinary Concludia `.arg` as a workspace without semantic
loss. This includes:

- connected graphs with one or more conclusions;
- `AND` and `OR` junctors;
- labeled and anonymous single-source `AND` clauses;
- undermines and undercuts;
- counterpoints targeting counterpoints;
- labels, slugs, truth tokens, kinds, and metadata.

Statement declaration order is preserved as the file's general presentation
order. Cludia may change it only through an explicit reorder operation; the
operation does not change logical relations.

Focused editing may be narrower than the representable format. Unsupported
focused creation does not authorize dropping or rewriting existing constructs.

The stable permissive marker is `profile="cludia"`. Pre-1.0
`profile="workspace"` is accepted as an input alias and migrates only on a
successful Cludia save. Rooted export removes the permissive profile marker.
Optional `meta version` remains graph/artifact metadata: Cludia preserves an
authored value but does not invent one for new workspaces or exports.

Concludia's JSON model distinguishes opaque server step identities from
display labels. Its human-oriented `.arg` DSL substitutes labels into the
declaration and relation positions, so those labels act as portable file-local
IDs. Cludia continues to model this portable layer rather than adding an opaque
identity field that Concludia's DSL does not carry.

Ordinary Cludia allocation keeps these local IDs monotonic. An explicit
`renumber` is a reviewed file-level identity migration and produces a complete
mapping; it is not equivalent to Concludia changing labels over unchanged
server identities. Stable cross-system provenance remains future integration
work if incremental synchronization is later required.

## Ergo compatibility for D88 and D89

Use [the schema 3 fixtures](../testdata/ergo/) for both generations.
Match a local inference by its source namespace and exact ID. Validate
the target as well for each undercut. Keep server identities and bindings
separate from display labels. A J positional reference in portable DSL
has already been resolved by Cludia before JSON emission.

The legacy and Ergo samples describe a prefix-only change *when the source
mapping establishes that correspondence*. A matching suffix alone cannot
establish it. In the distinct sample, E7 and J7 both exist and only J7
is defeated. A proposed J7 to E7 conversion there must report both IDs
before writing. Preserve prose, symbolic names and prior receipts. D89
preserves gaps and establishes correspondence only through reviewed
conversion. See [ADR 0019](decisions/0019-ergo-writer.md).

### Synchronizing an existing import

Use Concludia **0.76.0 or later** for D88 import and label comparison.
D86 enabled DSL reading and Cludia 1.6.0 (D87) enabled both file generations.
D89 changes the local writer independently of D90 server label migration.
For a new graph use the schema 3 snapshot unchanged.

For an existing destination, keep its graph and original source namespace.
Read `inferenceRenames` from `convert-ergo FILE --dry-run --json` on the
converted workspace. Check that `changed` is false. The complete map
survives ordinary saves in the v2 counter. It is absent from portable DSL.
Use the same workspace revision for the receipt and graph. For list and
component take incoming IDs from `junctors[].id`, for root from
`document.junctors[].id`.
Intersect the actual conversion pairs with the exact incoming inference
IDs in this slice and the original J identities verified at that destination.
For example, send this field beside `graphId` and `cludia` on incremental
preview, apply, retries and later comparisons, including label preview.

```json
{"inferenceRenames":{"J42":"E42","J7":"E7"}}
```

Omit newly authored E IDs and rows absent at either end. Stop on uncertain
identity. A default-source J key may have been a DSL position, even with
a saved mapping. Check independent import records and native JSON. When
required, supply verified native `bindings` keyed by incoming E IDs.
Cludia cannot derive those bindings. Check `previousLocalId`, `localId`,
`serverId` and scoped objections. A pure conversion must add no reasoning
and leave reviews intact. Incremental import alone leaves display labels
alone. Use a separate reviewed native label operation. Finish pending
requests before changing writers and retain original inputs for retries.

D90 should check the converted fixtures against the same native identities.
D95 should rehearse rollback on copies, including source mappings, reviews,
Views, links, historical notices and collision exceptions. Treat explicit
renumbering as a separate reconciliation. Concludia accepts canonical E/J
inference numbers below 2147483647 for JSON import. Portable DSL supports
a broader set of labels.

## Single-source interchange

Concludia 0.72.0 and Cludia both treat each `AND` clause as a separate
inference. In particular, these are two independent claims.

```text
argument example "Forecast"
premise P1 ::T "Rain and wind are forecast."
conclusion C1 "Rain is forecast."
  <- AND#E7(P1)
  <- AND#E8(P1)
undercut CP1 ::T "The first reading uses an expired forecast." -> inference E7:target C1
```

Only E7 is undercut. Use explicit labels across edits and products.
Concludia assigns internal IDs by clause position. Cludia preserves earlier
local numbering and writes explicit labels on export. For a warning about
ambiguous historical numbering, inspect the target and label the intended
clause before sharing the file. See [ADR 0015](decisions/0015-single-source-inferences.md).

For Concludia's incremental import, use the complete schema 3 output of
`list --json` or `component --json` with the Cludia profile, or an exportable
`root --json`. Every inference is in `junctors`. Import requires canonical
numeric IDs. Symbolic labels remain valid in portable DSL. Review a preview
before applying any changes, especially when identical clauses exist.

## Rooted export algorithm

Given selected root statement `R`:

1. Verify that `R` exists and is not a counterpoint.
2. Add `R` to the result.
3. For every junctor targeting an included non-counterpoint
   statement, include the complete relation and all of its sources.
4. Repeat step 3 recursively for newly included sources. Include every incoming
   justification; do not choose a preferred proof path.
5. For every included premise or other valid statement target, include all
   defeats attached to that statement.
6. For every included junctor, include all inference-scope defeats attached to
   that junctor at its included target.
7. For each included counterpoint, include:
   - its complete upstream justifications, if any;
   - every counterpoint targeting it;
   - the same information recursively for those counterpoints.
8. Repeat steps 3 through 7 to a fixed point whenever any statement, junctor,
   or defeat is newly included. In particular, sources introduced by
   a counterpoint's justification receive their own complete support closure
   and attached defeat chains.
9. Exclude workspace statements and components that are not reached by these
   typed traversal rules. Do not follow ordinary downstream support from the
   selected root into unrelated conclusions.
10. Emit included statements in their general workspace order.
11. Reconcile statement roles.
12. Set the selected root in export metadata.
13. Remove Cludia-owned allocator metadata such as `cludia-next-ids`.
14. Remove Cludia-profile metadata.
15. Validate under the Concludia profile.
16. Write the output atomically only if validation succeeds.

This is the **entire rooted structure**: all available upstream justifications
and their attached contestation, rather than one selected path.

Reachable undercut junctors remain in the export until the author explicitly
removes them. A repair that leaves the original junctor in the workspace does
not silently exclude it. Concludia-profile validation checks their structure,
not whether their sufficiency claims have survived semantic challenge.

## Role reconciliation

For the exported structure:

- selected root -> `conclusion`;
- non-counterpoint statement targeted by support -> `lemma`;
- unsupported non-counterpoint leaf -> `premise`;
- every counterpoint -> `counterpoint`.

Reconciliation must preserve local IDs where the Concludia profile permits.
Any label normalization must be deterministic and reported.

Truth handling follows the shared `.arg` rules. Export must not invent a
confidence value or silently assert unknown ground statements as true.

Propagated effective truth is not serialized into rooted exports. Export keeps
authored leaf tokens and support/defeat structure; Cludia and Concludia can
recalculate the grounded overlay. Legacy sourced truth remains preserved unless
the user explicitly applies Cludia's normalization repair before export.

## Defeats and semantic validity

Defeats are part of the exported argument, not reasons to omit the challenged
structure. A conclusion may therefore export as structurally valid while
remaining contested.

Structural export success means:

- the file parses;
- references and roles are valid;
- the rooted graph satisfies Concludia's topology;
- defeat targets are well-formed.

It does not mean every premise is true or every junctor semantically entails
its target. Those remain subject to Concludia's semantic validation process.
Calculated effective truth describes the structural three-valued consequence of
the current authored leaves and grounded defeat overlay; it is not a semantic
proof of the natural-language claims.

For human presentation, Cludia follows Concludia's role-aware notation:
effective `T/U/F` on lemmas and conclusions appears as `⊢/◇/⊬`. This is a
presentation of the same calculated overlay, not a file-format conversion.
`⊬ P` means the current argument does not prove `P`, not that it proves a
separate negation of `P`.

## Diagnostics

Failed export should identify actionable issues such as:

- missing source or target;
- defeat feedback or a loop use lacking independent proof;
- invalid defeat scope or target;
- premise that requires promotion;
- isolated element unexpectedly pulled into the closure;
- unsupported syntax or lossy serialization risk;
- Concludia-profile connectivity or root failure.

Diagnostics must use stable codes in JSON. Failure must not leave a partial
output file.

## Compatibility testing

The new repository should maintain fixtures representing:

- a disconnected workspace;
- the Concludia export of a selected root;
- an ordinary Concludia graph containing `OR`;
- a historical anonymous AND followed by an undercut on a generated ID;
- premise, inference, and recursive counterpoint defeats;
- a contested junctor coexisting with a repaired replacement;
- multiple justifications into one target;
- multiple conclusions sharing premises;
- invalid cycles and dangling references.

If Concludia and the new tool evolve separately, a small shared conformance
corpus is preferable to copying implementation assumptions between Scala and
Go.

### Counterpoints with supporting reasoning

A counterpoint may have both incoming support and a direct counterpoint
of its own. Rooted export keeps both, along with the original target of
each defeat. A counterpoint aimed at a junctor still names that exact
junctor and result. All relations participate in cycle detection.

Cludia 1.4.1 aligns strict validation with Concludia's editor. Servers
through Concludia 0.73.4 still reject a direct reply to a supported
counterpoint at import. Wait for the matching server update before
importing that shape. Keep the complete argument intact.

The Concludia profile reports `concludia_value_premise_defeat` for a
direct challenge to a value premise. Use a personal stance in Concludia
to express disagreement with the value. An objection to the inference
using that value remains valid. Cludia workspaces retain their existing
rules. See [ADR 0016](decisions/0016-counterpoint-export.md).

## Future integration

Possible later integrations include:

- importing a rooted closure directly through Concludia MCP;
- opening a Concludia graph as a new local inquiry workspace;
- promoting a connected component without writing an intermediate file;
- preserving stable cross-system IDs and provenance.

These must remain explicit operations. A local exploratory edit must never
silently mutate a published Concludia graph.
