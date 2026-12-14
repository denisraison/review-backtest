# Nightly run (host side)

A Paseo schedule starts you on the host, in `~/workspace/review-backtest`. You do not write product code: the worker in the devvm VM does. Never read or open `~/workspace/review-backtest-checks` or anything outside this repo except what the steps name. Stop at the first step that fails and say which in your final message.

1. **Sync.** `git checkout main && git pull --ff-only origin main`, then `devvm host --no-input` (starts the VM), then `git push devvm main:main`.
2. **Build.** Run the worker in the VM, at most 3 hours:
   `ssh devvm-review-backtest 'cd /home/denis/workspace/review-backtest && timeout 3h claude -p "$(cat docs/worker.md)" --permission-mode bypassPermissions'`
   Keep its final message.
3. **Bring the work back.** `devvm clone fetch --json`. For each new or changed `devvm/task/*` branch: `git push origin devvm/task/<x>:task/<x>`, then open a PR to main with `gh pr create --head task/<x> --base main`, the title from the branch's last commit subject, and a body made of that commit's body plus "Built by the nightly worker in the devvm VM; see the Paseo session for the transcript." If the PR exists, the push updates it.
4. **Fresh review.** For each PR from step 3, start a subagent with only `docs/reviewer.md`, the task's spec section from `docs/specs/backtest-cli.md` (the section named in `docs/tasks.md`), and the output of `gh pr diff <n>`. Post its answer with `gh pr review <n> --comment --body-file -`. Never approve or merge.
5. **CI.** Wait for the PR's checks (`gh pr checks <n> --watch`, at most 15 minutes).
6. **Finish.** `devvm stop --no-input`. Final message, short: for each PR its link, CI result, the reviewer's last line, open questions from `QUESTIONS.md` if any, and the worker's notes. If no task was ready, say so.
