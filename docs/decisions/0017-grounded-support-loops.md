# ADR 0017 · Admit independently grounded support loops

- Accepted 2026-12-30 for Cludia 1.5.0
- Supersedes the positive cycle ban in ADR 0004. Refines the combined
  check in ADR 0016, Ledger ordering in ADR 0010 and evaluation in ADR 0014.
  Retains the identity and shared mutation rules of ADRs 0015 and 0013.

## Context

A reconstruction of Scholium 2 returns to an earlier proposition through
a different argument. Duplicating that proposition hides the dependency.
Rejecting every cycle loses the argument. Accepting circular assumptions as
evidence invents a proof. We follow Concludia 0.74.3's journal rules
(GroundedProof, GroundedSupport and CyclePolicy at
`9f4b46a6a48f5ce62300140644fcdee4e847d82c`).

## Decision

Represent support as source → junctor → target. Add every attack from its
counterpoint to the challenged statement or exact junctor. Reject any
attack internal to a strongly connected component (SCC) of this combined
graph, including self-defeats, dormant objections and rebutted attacks.
Acceptance cannot be allowed to determine whether its own inputs are safe.

Start derived nodes at U on every pass. Only authored leaf premises and
counterpoints supply initial evidence. Evaluate base truth, compute
grounded acceptance among true objections (including an undercut of an
objection's inference as a reply), then freeze the applicable defeats.
Rebuild the effective network with undermined premises F and disabled
uses removed. A statement losing every incoming use is F. Its junctors
still evaluate their inputs. Each settled T or F travels once per outgoing
link. AND settles on any F or all T, OR on any T or all F. Statements
combine available uses by OR. Unsettled nodes stay U. This finite queue
cannot manufacture a T without a finite proof.

Classify each use after settlement. Direct defeat takes precedence.
For a true available group withhold its target throughout a fresh proof,
leaving it U with no incoming evidence. Keep defeats fixed. An AND needs
all sources and an OR needs one. A success is independent. A failure is
`circular` and identifies the previously true immediate sources that lost
proof. This label never turns off an edge. Outside a live SCC or with an
earlier proof depth than the target, independence already has a witness.
Otherwise share one exclusion per target within the SCC, using settled
external inputs. Many independently grounded targets in one large SCC
can still require quadratic work on a sparse graph.

Separately, set external U facts to F in a diagnostic copy. Find SCCs
among nodes still unresolved. Participating uses and statements are
`unsupported_loop`. Other unresolved statements are
`depends_on_unsupported_loop`. An AND requiring an unknown external
premise fails this diagnostic assumption and alone warrants no loop
warning. Other unavailable proofs are unproven. Never publish truth from
this diagnostic pass. Keep the defeat-induced truth change marker separate.

## File and mutation boundary

A local file cannot attest to past admission. Treat opening it as reading
retained state, even without workspace metadata. Enforce all ordinary
profile checks and defeat safety. Warn about non-independent loop uses.
Never write proof history or infer historical validity from a successful
read. Manual changes outside Cludia cannot be policed.

Compare the complete proposed graph with the loaded snapshot for focused
commands, previews, TUI and atomic batches. Use structural support SCCs,
including disabled edges. A participating group expands the region if new,
retargeted, given a different connector or given any new source. Compare
sets after identity-preserving rewrites. Check every participating group
in that resulting SCC, including old return paths after a merge. All must
be independent under the final effective defeats. Losing grounds, removing
sources, adding objections or changing truth alone triggers no readmission.
Bijections such as renumber preserve the reasoning.

Workspace validation checks retained state. Strict Concludia validation
and rooted export check every loop as new. Root inspection returns the
complete closure even when ineligible. A failed export writes nothing.
This deliberately separates preservation from fresh journal admission.
The legacy actor backend remains acyclic.

## Example and navigation

Suppose P and Q independently establish A and B respectively. Given
valid inferences A → B and B → A, withholding either target leaves the
other established. An undercut of Q → B leaves both proven through P.
Now B → A is circular via B. If P → A also falls, both results become U.
A consequence relying only on B is downstream, while an independently
supported alternative remains proven. Rebutting both objections restores
fresh admission. See TestScholium for the longer reconstruction.

Ledger orders SCCs topologically and keeps document order within each,
moving the requested root last. Depth counts inter-component steps.
Forward references inside a block are intentional. Top retains its
no-outgoing-support definition. Use search or an exact ID to enter a
component without a sink. A selected Ledger limits display only.
