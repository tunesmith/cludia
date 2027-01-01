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
