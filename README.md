# review-backtest (working name)

Proves from a team's own pull request history which PRs could have skipped human review, and how safe that would have been, with a confidence bound. For engineering teams adopting coding agents who want evidence, not faith, before letting changes skip review.

Status: stage 1 of 7 (fetch) built and merged; the spec is `docs/specs/backtest-cli.md`.

## How work flows

All of it lives on GitHub, so nothing is lost if a machine dies:

1. **Idea** and **proof of concept**: issues labelled `idea` and `poc`; a proof's code sits on a branch and its result is a comment with the numbers.
2. **Spec**: a PR adding `docs/specs/<name>.md`. Merged means approved.
3. **Tasks**: issues cut from the spec, each linked to the tasks it is blocked by. Labelled `ready`, they are queued.
4. **Build**: `scripts/factory` checks every few minutes and starts the next piece of work: feedback on an open PR first, then the oldest `ready` issue with no open blockers. The worker is Claude in a sealed VM with no GitHub access, following `docs/worker.md`, in a session the maintainer can watch and steer. `building` marks the issue meanwhile.
5. **PR**: when the worker finishes, the factory pushes its branch as the `denisraison-factory` bot and opens a PR that closes the issue. Small choices are listed in the PR under "Decisions made". A real decision is posted on the issue as "Needs a decision" with the `needs-decision` label, which notifies the maintainer; the answer, as a comment, sends it back to the factory.
6. **Review**: CI (`.github/workflows/ci.yml`: format, vet, tests, zizmor, and `scripts/guard` from main, which fails if anyone but a maintainer or Dependabot changes a protected path, or a test disappears) and one AI reviewer (`.github/workflows/review.yml`, run from main, no shell). The maintainer merges, or comments and the factory fixes it.

Run your own: `scripts/factory` reads every installation detail from the environment (`factory.env.example`): the repo, the bot's GitHub App, the maintainer, the VM. The maintainer's server runs a pinned copy of it, so a change to the script here takes effect only when the maintainer moves the pin, and the installation's values stay private.

The rules: `AGENTS.md` for code, `REVIEW.md` for review, `docs/worker.md` for the worker. Nothing else restates them.

GitHub settings are the lock: main needs a PR, `check` green, CodeQL clean and the maintainer's code-owner approval (`.github/CODEOWNERS`), with a pull-request bypass for the maintainer's own PRs. Only the bot pushes `task/*`, only the maintainer and Dependabot push other branches, tags are locked. The bot has contents, pull requests and issues only. Actions are pinned to SHAs from an allowlist, and only collaborators can comment (until 14 Jun 2027).

The machinery is frozen until stages 2 to 7 ship. It changes only to fix a failure the factory actually hit.

- `notes/`: spike and research notes, including the factory's original design and sources.
