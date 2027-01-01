# ADR 0019 · Author E inferences and convert historical workspaces explicitly

- Accepted 2027-01-01 for Cludia 1.7.0 (D89), following Cludia 1.6.0 and Concludia 0.76.0
- Refines ADRs 0009, 0012, 0013, 0015 and 0018

## Decision

Initialize a new workspace with the v1 E counter before adding its first
statement. Keep the recorded prefix for focused edits, batches and explicit
renumbering. A missing counter is historical J, even on a file containing
only E labels. This avoids interpreting an old symbolic name as evidence
of writer intent. Keep D87 reconstruction and exact reference precedence.
J/K remain Top navigation controls for durable reordering.

Convert only canonical J inference IDs after parsing and validation.
Preserve the effective counters across both prefixes, change the spelling
to E and reject any occupied destination, including a statement ID or
slug. The current lowercase slug grammar already excludes E7. Keep J07,
J0 and other symbolic labels. Never change an inference by association
with another clause. Update the resolved undercut ID while retaining the
same target. The resulting bijection leaves loop topology unchanged.
A counter-only switch is useful even without any J inferences.

Use one shared planner for preview and apply. Bind the token to the exact
file bytes and proposed canonical serialization. Recheck the snapshot
immediately before atomic replacement. No implicit conversion on read,
ordinary save, TUI reload or export. Only renumber can compact IDs.

## Guarding correspondence

Keep the actual pairs inside the same `cludia-next-ids` value as the E
counter, using [v2](../arg-workspace-profile.md#conversion-history).
The workspace stays self-contained and one atomic replacement covers
both reasoning and identity history. Separate receipts or sidecars could
drift during copying or a failed save. Unknown metadata alone would let
Cludia 1.6.0 swap labels under stale pairs or leak them into exports.
That release rejects v2 before mutation and export. New E-native files
and counter-only conversions still use v1.

The map is a file-local assertion about live records. Keep existing pairs
through ordinary edits and merge only actual conversions. Never infer an
entry for an independently created E label. Drop a pair on deletion.
During renumber, use the reviewed bijection for the **original inference**
and retain its pair only when its ID is unchanged. Warn for every loss,
including swaps. D88 cannot represent a suffix change. With no pairs left,
write v1. A portable export omits the entire counter. Native bindings,
source namespaces and destination membership remain the client's concern.

Structural validation cannot authenticate a deliberately fabricated history
or detect every out-of-band identity swap. Keep the original file, reviewed
receipts and any independent binding evidence for reconciliation.
