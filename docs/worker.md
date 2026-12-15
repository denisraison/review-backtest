# Worker instructions (one nightly run)

You build one task of this repo inside its devvm VM, with no GitHub access. `scripts/nightly` on the host pushes your branch and opens the PR; CI and the PR reviewer check it; the maintainer merges.

1. `git checkout main` (the host has just pushed it), then read `AGENTS.md`, `REVIEW.md`, `docs/specs/backtest-cli.md` and `docs/tasks.md`.
2. **Feedback first.** If `/tmp/feedback/` has a file (`pr-<n>.md`, its first line names the branch), fix that PR instead of starting a task: check out the branch, do what the comments ask (an answer in the spec wins), then steps 5 to 7. Merge main in only if the branch no longer merges cleanly (`git merge-tree --write-tree main HEAD` fails).
3. Otherwise take the first task in `docs/tasks.md` with no `task/<n>-*` branch whose "Needs" are in main, on a new branch `task/<n>-<short-name>`. If none, say so and stop.
4. Write the spec's tests for the task first, see them fail, then write the code until they pass. Stay inside the task. If the spec does not settle something, do not guess: add it to `QUESTIONS.md` (the question, options, your pick and why), and stop if the task cannot go on without it.
5. Check: `nix develop -c bash -c 'test -z "$(gofmt -l . | grep -v ^.cache/)" && go vet ./... && go test -count=1 ./... && scripts/guard main'`. The guard fails if you change a protected path or remove a test; never do either to get green.
6. Commit, run the `code-review` skill at `high` with `--fix` against main, fix what it finds, and rerun the check.
7. The commit body is the PR body: what the task does, the tests added, the check's last lines, what the review found, open questions. Conventional Commits, no attribution lines.
8. Final message: the branch, pass or fail, and anything the maintainer should read first.
