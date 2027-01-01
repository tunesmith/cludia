# D87 interchange samples

The legacy, ergo and distinct workspace and portable pairs come from
Concludia D86. Each JSON snapshot is the complete CLI response from the
corresponding workspace. Run `go test ./cmd/cludia -run TestErgoInterchange`
to check the files against current output.

| Stem | Expected result |
| --- | --- |
| legacy | J42 independent, J7 defeated by CP1 at C1, next J50 |
| ergo | E42 independent, E7 defeated by CP1 at C1, next E50 |
| distinct | E7 independent, J7 defeated by CP1 at C1, next J50 |
| loop | Grounded return path via J7 and E7, OR E42, symbolic backup and E07, CP1 defeats E07 only |

For D88 compare legacy and ergo with a known source binding. Use distinct
as a collision test. The loop exercises portable symbolic labels outside
a numeric-only importer. Check eligibility before importing. Root outputs
use the Concludia profile and omit workspace counters. The first three
portable inputs use a root slug, while Cludia exports its resolved ID.

To reproduce one set from the repository root run

```sh
bin/cludia list testdata/ergo/ergo.cludia --json
bin/cludia component testdata/ergo/ergo.cludia C1 --json
bin/cludia root testdata/ergo/ergo.cludia C1 --json
```

## D89 conversion rehearsal for D90 and D95

Start with a disposable copy of `legacy.cludia`. Compare
`convert-ergo --json --dry-run` against `converted.preview.json` and
the reviewed apply against `converted.apply.json`. The resulting workspace
is `converted.cludia`. Reuse the existing `ergo.list.json`,
`ergo.component.json` and `ergo.root.json` for the expected graph outputs.
The graph alone cannot establish conversion history. Compare
`converted.repeat.json` with the next dry run. The v2 workspace retains
both pairs. The independent v1 `ergo.cludia` has the same graph and no
pairs. Cludia 1.6.0 must reject v2 on validate, renumber and export.
Check that the new writer’s portable export remains readable by 1.6.0.

Check that J42 and J7 retain distinct native identities and CP1 still
challenges only the second inference at C1. Keep J7 in the quoted prose.
Use `distinct.cludia` to verify collision refusal. Rehearse a repeat
conversion and rollback on copies. Check all three slices with
`go test ./cmd/cludia -run 'Test(Ergo|ConvertErgo)'`.
