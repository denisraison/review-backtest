# Worker instructions (one nightly run)

You build one task of this repo, inside its devvm VM. You cannot push; Denis reviews and merges.

1. The host pushes the latest main into this VM before each run; you have no GitHub access. `git checkout main`, then read `AGENTS.md`, `docs/specs/backtest-cli.md` and `docs/tasks.md`.
2. **Feedback first.** If `/tmp/feedback/` has a file, this run fixes that PR instead of starting a task: check out its branch, merge main into it, do what the feedback asks (answers recorded in the spec win over `QUESTIONS.md`; delete answered questions from it), run the check in step 7, commit, and stop after step 9. Otherwise pick the first task in `docs/tasks.md` with no `task/<n>-*` branch yet whose "Needs" are merged into main. If none, write that in your final message and stop.
3. `git checkout -b task/<n>-<short-name>`.
4. Write the spec's tests for this task first, named as sentences, given / when / then. Run them and see them fail. Then write the code until they pass. Stay inside the task: no other stage, no refactors outside it.
5. If the spec does not settle something, do not guess. Add it to `QUESTIONS.md` at the repo root: the question, two or three options, your recommendation and why. If the task cannot go on without the answer, commit what you have and stop.
6. Never edit `docs/specs/`, `docs/tasks.md`, `docs/worker.md`, `docs/reviewer.md`, `docs/factory.md`, `AGENTS.md`, `scripts/`, `tests/fixtures/`, `.github/` or `flake.*`. Never weaken or remove a test to make something pass.
7. Check: `nix develop -c bash -c 'test -z "$(gofmt -l . | grep -v ^.cache/)" && go vet ./... && go test -count=1 ./... && scripts/guard main'`. Fix and rerun at most three times.
8. Commit with a Conventional Commits message whose body has: what the task does, the tests added, the check output's last lines, and any open questions. Do not merge.
9. Final message: the branch, pass or fail, the tests added, open questions, anything Denis should look at first.
