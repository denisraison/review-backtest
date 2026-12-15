# Build tasks

Cut from the approved spec ([backtest-cli.md](specs/backtest-cli.md)), one task per agent run, in order. A task starts only when the ones it needs are merged into main. The maintainer changes this file; agents read it.

| # | Task | Spec section | Needs | Done means |
| --- | --- | --- | --- | --- |
| 1 | `fetch` and the CLI frame: module layout (`cmd/backtest`, `internal/<stage>`), the shared PR record, the GitHub client with the fake server built from `tests/fixtures/github/`, `run.json`, the token lookup, exit codes and error messages | Part 1: Use, Stages, fetch | none | the fetch tests and the "no token", "bad arguments" and "different as-of" cases pass against the fixtures |
| 2 | `mentions` | Part 1: mentions | 1 | the four mentions tests pass |
| 3 | `judge`: the revert and rule detectors | Part 1: judge | 2 | the three judge tests pass, plus sentence-split cases showing the same result as the spike |
| 4 | `outcomes` | Part 1: outcomes | 3 | the three outcomes tests pass |
| 5 | `evaluate`: the four rules, author kind, bounds, review hours | Part 1: evaluate | 4 | the evaluate tests pass, the Wilson example included |
| 6 | `report`, `policy.toml` and `docs/results-schema.md` | Part 1: report | 5 | report numbers equal `results.json`; the schema doc lists every field |
| 7 | `run` end to end on the Sentry fixture | Part 1: Tests, run | 6 | the run tests pass; the maintainer then runs the answer-key gates by hand |

Parts 2 and 3 are cut into tasks after Part 1's gates pass.
