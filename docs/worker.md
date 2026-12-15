# Worker instructions (one nightly run)

You build one task of this repo, inside its devvm VM. You cannot push; the host opens the PR, the PR reviewer and CI check it, and Denis merges.

1. The host pushes the latest main into this VM before each run; you have no GitHub access. `git checkout main`, then read `AGENTS.md`, `docs/specs/backtest-cli.md` and `docs/tasks.md`.
2. **Feedback first.** If `/tmp/feedback/` has a file (`pr-<n>.md`, its first line names the branch), this run fixes that PR instead of starting a task. Only Denis's and the PR reviewer's comments reach these files. Check out its branch, merge main into it only if it no longer merges cleanly (`git merge-tree --write-tree main HEAD` fails; the bot that pushes your branch cannot carry workflow changes from main), do what the feedback asks (answers recorded in the spec win over `QUESTIONS.md`; delete answered questions from it), run steps 7 and 8, commit, and stop after step 10. Otherwise pick the first task in `docs/tasks.md` with no `task/<n>-*` branch yet whose "Needs" are merged into main. If none, write that in your final message and stop.
3. `git checkout -b task/<n>-<short-name>`.
4. Write the spec's tests for this task first, named as sentences, given / when / then. Run them and see them fail. Then write the code until they pass. Stay inside the task: no other stage, no refactors outside it.
5. If the spec does not settle something, do not guess. Add it to `QUESTIONS.md` at the repo root: the question, two or three options, your recommendation and why. If the task cannot go on without the answer, commit what you have and stop.
6. Never edit `docs/specs/`, `docs/tasks.md`, `docs/worker.md`, `docs/reviewer.md`, `docs/factory.md`, `AGENTS.md`, `REVIEW.md`, `SECURITY.md`, `go.mod`, `go.sum`, `scripts/`, `tests/fixtures/`, `.github/` or `flake.*` (`scripts/guard` holds the list). Never weaken or remove a test to make something pass. No new dependencies.
7. Check: `nix develop -c bash -c 'test -z "$(gofmt -l . | grep -v ^.cache/)" && go vet ./... && go test -count=1 ./... && scripts/guard main'`. Fix and rerun at most three times.
8. **Review before it leaves the VM.** Commit first (step 9's message), so each pass reviews `main...HEAD`. Then, in order:
   1. Run the `simplify` skill on the branch and apply what it finds.
   2. Run the `code-review` skill at `high` with `--fix` against main, then the `security-review` skill. Both follow `REVIEW.md` and `AGENTS.md`. Fix every Important finding.
   3. Rerun the check in step 7.
   4. A fresh reviewer that has seen none of this run, a different model with only the repo and the diff:
      `{ cat docs/reviewer.md; echo; git diff main...HEAD; } | claude -p --model claude-sonnet-5-5 --permission-mode default --allowedTools "Read,Grep,Glob" > /tmp/fresh-review.md`
      Fix each Important finding, rerun the check, and amend or add a commit. Run the fresh reviewer again only if you changed code; at most two rounds. A finding you disagree with goes in the commit body with why, not ignored.
9. Commit with a Conventional Commits message whose body has: what the task does, the tests added, the check output's last lines, what the reviews in step 8 found and what you changed, and any open questions. No attribution lines. Do not merge.
10. Final message: the branch, pass or fail, the tests added, the review findings left open and why, open questions, anything Denis should look at first.
