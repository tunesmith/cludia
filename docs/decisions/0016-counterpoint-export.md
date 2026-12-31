# ADR 0016 · Validate exported defeats by target role

- Amended by [ADR 0017](0017-grounded-support-loops.md) for grounded support loops.
- Status: Accepted
- Date: 2026-12-29
- Refines ADRs 0002, 0004 and 0014

## Context

Concludia can add a counterpoint to a supported counterpoint. Its
historical import check required a leaf for both premise and counterpoint
targets. Cludia inherited that restriction and refused to export reasoning
that the editor could create.

## Decision

The Concludia profile accepts counterpoint targets with or without
incoming support. Preserve their entire reasoning and any further
counterpoints in rooted export. Check the target role and retain the
combined cycle check. Limit direct premise attacks in this profile to
factual premises, as required by Concludia's value stance model.
Undercuts still refer to an exact junctor and result.

## Consequences

The workspace profile, evaluation and data formats are unchanged.
Existing workspaces containing attacks on values remain readable. Strict
export must explain the incompatibility and leave the source intact.
Deploy the corresponding Concludia importer before submitting newly
exportable replies. Removing a reply or its evidence to fit an older
server would change the argument.
