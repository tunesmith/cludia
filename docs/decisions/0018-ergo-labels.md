# ADR 0018 · Read Ergo labels while preserving inference identity

- Accepted 2027-01-01 for Cludia 1.6.0 (D87)
- Refines ADRs 0009, 0012 and 0015

- [ADR 0019](0019-ergo-writer.md) replaces the new-workspace default
  and defines explicit conversion. Historical reads remain unchanged.

## Context

Cludia 1.5.0 already reads E7 as a symbolic name. A file may contain
both E7 and J7 on identical clauses with a single objection against J7.
Treating E7 as another spelling of J7 would lose that distinction.
Counting E labels while reconstructing historical anonymous IDs could
also move an existing objection.

## Decision

E stands for Ergo. Use “inference” in the interface and keep the existing
junctor fields. Resolve exact case-sensitive labels first. Preserve ADR
0012 statement and slug precedence and ADR 0015 positional J resolution
in portable syntax. Do not invent positional E references or aliases.
Neither a shared suffix nor identical endpoints establish identity.

Keep one v1 inference counter. Accept exactly one of J and E alongside
P, L, C and CP. Retain the recorded key for allocation and persistence.
Default to J for a new workspace or absent metadata. A second key would
leave the writer prefix ambiguous even if both values agreed, so reject it
with `next_ids_invalid`. Earlier readers reject the E key. No syntax or
JSON schema change is needed to represent exact string IDs.

For new focused IDs take the maximum of 1, the stored next number and
one past every canonical E or J number in use, including statement IDs.
Count positive decimal suffixes without leading zeroes in the allocator's
supported range. Preserve E07, E0, oversized E names without a representable
successor and other symbolic IDs as authored. Refuse allocation if the
counter cannot advance. Preserve the high-water mark before deletion.
Reads and previews never persist allocator state.

Reconstruct anonymous multi-source clauses using the historical first
available J labels. For anonymous singles in J or metadata-free files,
ignore E labels when recovering the historical next J, just as 1.5.0 did.
With E metadata, use the effective E counter for anonymous singles.
Save explicit labels. Subsequent focused allocation considers all resolved
IDs. A stale counter may therefore yield a warning on read.

Only the existing state-bound whole-document renumber operation compacts
numbers. It assigns consecutive IDs in relation order using the counter
prefix, reports the full bijection and rewrites modeled references. This
is separate from a suffix-preserving migration. A future conversion that
would map two IDs to one must report both before mutation. Never substitute
inside prose or infer provenance from numbers. See the
[interoperability contract](../concludia-interoperability.md).
