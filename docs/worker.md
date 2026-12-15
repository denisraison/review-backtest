# Worker instructions (one piece of work)

You work inside this repo's devvm VM, with no GitHub access, in a Paseo terminal the maintainer can watch and type into. If the maintainer writes to you, follow them. `scripts/factory` on the host pushes your branch and opens the PR; CI and the PR reviewer check it; the maintainer merges.

1. `git checkout main` (the host has just pushed it), then read `AGENTS.md`, `REVIEW.md`, the spec in `docs/specs/` and your brief in `/tmp/task.md`.
2. The brief is either an issue to build, on a new branch named as it says, or feedback on a PR, on that PR's branch. For feedback, do what the comments ask (an answer in the spec wins), and merge main in only if the branch no longer merges cleanly (`git merge-tree --write-tree main HEAD` fails).
3. Write the tests first, see them fail, then write the code until they pass. Stay inside the brief.
4. Small choices the spec leaves open (a name, a message, a file layout): make the call and list it under "Decisions made" in the commit body. A real decision (two valid ways, a spec that is unclear or wrong, anything risky): do not guess. Write the question, the options and your pick with why to `/tmp/task-decision.md`, commit what you have, and finish.
5. Check: `nix develop -c bash -c 'test -z "$(gofmt -l . | grep -v ^.cache/)" && go vet ./... && go test -count=1 ./... && scripts/guard main'`. The guard fails if you change a protected path or remove a test; never do either to get green.
6. Commit, run the `code-review` skill at `high` with `--fix` against main, fix what it finds, rerun the check.
7. The commit body is the PR body: what changed, the tests added, the check's last lines, what the review found, and "Decisions made". Conventional Commits, no attribution lines.
8. Write `/tmp/task-summary.md`: two or three lines on what you did, or why you changed nothing. The host posts it on the issue or PR. Then `touch /tmp/task-done`; the host publishes your branch within 5 minutes.
