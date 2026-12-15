# review-backtest (working name)

Proves from a team's own pull request history which PRs could have skipped human review, and how safe that would have been, with a confidence bound. For engineering teams adopting coding agents who want evidence, not faith, before letting changes skip review.

Status: stage 1 of 7 (fetch) built and merged; the spec in `docs/specs/backtest-cli.md`, the order in `docs/tasks.md`.

## How agents build it

GitHub is the lock: nothing reaches main without the maintainer's approval and a green check, and those rules live in GitHub's settings, not in prose. Each night a plain script wakes the worker in a sealed VM with no GitHub access. The worker builds the next task test-first (`docs/worker.md`), and the script pushes its branch as a bot that can open PRs but never merge or touch CI. CI runs the tests plus one small guard taken from main. One AI reviewer, also run from main, comments only when `REVIEW.md`'s bar is met. The maintainer reads the PR on his phone and merges.

The pieces, one job each:

- `scripts/nightly`: the run. A nightly timer starts it as a dedicated `factory` Unix user that holds only the bot's key and its own Claude logins. One task, or one round of PR feedback, per night. Only the maintainer's and the PR reviewer's comments reach the worker; branch names are checked before use. A failed night sends the maintainer one alert.
- `.github/workflows/ci.yml`: format, vet, tests, `scripts/guard` from main (fails if anyone but a maintainer or Dependabot changes a protected path, or a test disappears), and zizmor on the workflows.
- `.github/workflows/review.yml`: the PR reviewer. Runs from main, has no shell, reads the diff from a file.
- `AGENTS.md` holds the code rules and `REVIEW.md` the review bar. Nothing else restates them.
- GitHub settings: main needs a PR, `check` green, CodeQL clean and the maintainer's code-owner approval (`.github/CODEOWNERS`), with a pull-request bypass for the maintainer's own PRs. Only the `denisraison-factory` GitHub App pushes `task/*`, only the maintainer and Dependabot push other branches, tags are locked. The App has contents and pull requests only. Actions are pinned to SHAs from an allowlist, and only collaborators can comment (until 14 Jun 2027).

The machinery is frozen until stages 2 to 7 ship. It changes only to fix a failure the factory actually hit.

- `notes/`: spike and research notes, including the factory's original design and sources.
