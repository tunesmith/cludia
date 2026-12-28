# ADR 0015: Give each inference a durable identity

- Status: Accepted
- Date: 2026-12-28
- Refines ADRs 0002, 0003, 0004, 0008, 0009 and 0014

## Context

Cludia 1.3.0 read an anonymous one-source clause as a direct edge and
rejected a label on it. Concludia 0.72.0 gives every clause an identity.
Two claims with the same endpoints can face different objections. A direct
edge cannot carry that distinction.

## Decision

Each clause declares a junctor with distinct sources and exactly one
target. AND takes one or more sources. OR takes at least two. An accepted
undercut disables only its named inference at that target. Each alternative
participates independently in grounded evaluation and rooted export.

A sole source needs explicit opt-in at creation, per derivation. It must
suffice by itself or faithfully represent the original author's claim.
Never hide a missing bridge or use a temporary shortcut. The record may
still be contested. Authors may add sources or substitute one in place.
Removing a source must leave at least two because reducing a conjunction
to one statement would silently make the stronger claim without opt-in.
Create that inference separately and review its objections. Whole-inference
removal and deletion keep their existing safeguards.

## Reading historical files

Keep file order. Reserve statement IDs and explicit labels first. Assign
anonymous multi-source clauses the same first available J numbers as in
1.3.0. Then assign anonymous single-source clauses in encounter order,
starting at the greater of the recorded next J and one past the largest
canonical J in use. This keeps deletion gaps and historical references
intact. Reads make no file changes. Canonical serialization writes every
label, including in rooted exports.

Explicit labels win. Concludia also permits a positional J number that
counts every clause. Resolve it against the named target. A labeled
single-source clause rules out the historical Cludia grammar, so use
Concludia positions in that case. Otherwise, if positional resolution would
move a valid historical multi-source undercut to another clause at the
same target, preserve Cludia's interpretation and warn with
`inference_reference_ambiguous`. For example, in this historical file J1
still refers to the second clause.

```text
argument legacy "Legacy"
premise P1 ::T "First"
premise P2 ::T "Second"
conclusion C1 "Result"
  <- AND(P1); AND(P1, P2)
undercut CP1 ::T "Missing condition" -> inference J1:target C1
```

Cludia writes `AND#J2(P1)` then `AND#J1(P1, P2)`. Both products now
resolve the objection to the second clause. When reading unlabeled text
from Concludia, check this warning before editing or exchanging it. If
the first clause was intended, explicitly label that clause and use its
label in the undercut.

Earlier Cludia also accepted anonymous unary OR as a direct edge. No
tracked example used it. Validation diagnoses it and prevents a rewrite.
The author must decide whether AND or an additional alternative was intended.
An empty entry such as `AND(P1,)` likewise needs explicit correction.

## Consequences

No new syntax or document version is required. Earlier Cludia clients
cannot read labeled single-source AND. Upgrade collaborators before saving
such files. Schema 3 already carries identified junctors and permits
omitting an empty direct-support array. Keep the existing zero counts
and required empty arrays for script compatibility. The batch opt-in is
optional and preserves existing requests. See [CLI JSON](../cli-json.md).
