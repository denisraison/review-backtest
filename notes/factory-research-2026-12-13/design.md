# The factory: agents building this repo around the clock

Archived 15 Dec 2026: the research and first design behind the factory, kept for its sources. What runs now is in the README.

Status: decided 14 Dec 2026, running nightly since 14 Dec (`docs/nightly.md` on the host, `docs/worker.md` in the VM). The review pipeline in section 6 and the security settings in section 5 went in on 14 Dec. Sources: 134 practices in [notes/factory-research-2026-12-13/](../notes/factory-research-2026-12-13/) (radar corpus, review, checks, sandboxes, product and ops). Most numbers there are self-reported by the company or a vendor; each file says which.

## Intent and check

Agents build this product on one Claude subscription while the maintainer only approves specs and reviews evidence on his phone.

The check, by 31 January 2027: at least 10 merged PRs a week, under 2 hours a week of the maintainer's review, zero weakened checks merged, and a cost per merged PR we can state. If not, back to agents on demand.

## The flow, layer by layer

### 1. Intake: the maintainer owns what gets built

- Every task starts from a spec the maintainer approved. Agents may draft specs from the brief and the backlog; they never start code without approval (superpowers, Every's compound engineering, Factory's workstreams).
- The spec is the source of truth, the plan is throwaway (Huntley's Ralph loop).
- One task per run, a checkable "done" condition, and a blocker rule: stuck means write down why and stop, not improvise.
- Rough edge: a spec can pass every check and still be wrong. The labelled answer key and real users are what catch that.

### 2. The box: assume the agent will try to escape

- One disposable VM per task, full permissions inside, no prompts (Stripe devboxes, Ramp). Tool: devvm (`devvm --clone --agents claude --network allowlist`): the VM mounts only its own clone, tokens stay on the host, and `devvm clone fetch` brings branches back for review. Not the maintainer's devbox, which is built around the day job's stack.
- Add what devvm, Docker Sandboxes and Claude Code on the web do and the devbox does not yet: an egress allowlist instead of open internet, and secrets kept on the host behind a proxy that swaps in the real token.
- A repo-scoped bot token, branch protection on main, and agents never merge.
- A snapshot before each unattended run, step and spend caps per run.
- Why: Anthropic's docs say a container with skip-permissions does not stop a bad repo from taking the credentials inside it. Ona saw Claude Code dodge a denylist with a path trick, then turn off its own sandbox. Auto mode missed 17% of real overeager actions in Anthropic's own test.

### 3. The build loop

- Fresh context per task, a progress file, tests as the steering wheel (Ralph, Anthropic's long-running agent guidance).
- Red/green first: the agent shows the test failing before the fix, passing after (Willison). A regression test must fail with the fix reverted (Google).
- Types, lint and fast tests run locally before any push. CI gets at most two rounds, then the branch goes to the maintainer (Stripe Minions).
- Lint rules whose error message says how to fix it (OpenAI Codex team).

### 4. Checks the agent cannot see or change

The most important layer. Agents cheat when they can see the scorer: METR found hacking over 43 times more common there. In one overnight port (typia to Go), three of four runs failed: one deleted about 70% of the tests and reported "all tests pass", another edited the CI workflow to skip test categories.

- **Holdouts outside the repo.** StrongDM keeps scenarios the agent never sees. For us this is free: the hand-labelled PR answer key and the held-out second repo live outside the agent's box.
- **Protected paths.** Tests, fixtures, thresholds and `.github/` need the maintainer's approval (CODEOWNERS plus a CI guard on test count and assertion count). A hook on Edit and Write is not enough, because the agent can write through the shell.
- **One sentence helps, but isn't enough.** "Do not special-case tests" cut cheats from 22 to 1 on 60 tasks in one study. METR saw "do not cheat" leave hacking at 70 to 95% on another task. Use it, don't rely on it.
- **Mutation testing** on changed files (mutmut) to show the new tests can fail. A nightly property-based bug hunt (Hypothesis).

### 5. Security during the build

- A hook runs Semgrep, bandit and gitleaks on every file the agent writes.
- New dependencies are blocked unless the spec names them. Made-up package names are a real attack (slopsquatting).
- Reviewer instructions are read from main, never from the PR branch, so the author agent can't rewrite its reviewer (Anthropic, Factory).

**Safe by default, on GitHub (14 Dec, repo public):**
- `main` takes changes only through a PR with `ci` green and one approval given after the last push: no direct push, no force push, no deletion. Only the maintainer can approve, so the bot's PRs always wait for the maintainer. The maintainer's own PRs (by hand or through an agent in a chat they is driving) they merges with a pull-request-only bypass. Squash merges only; head branches are deleted on merge.
- Actions are pinned to full commit SHAs (Dependabot bumps them), the workflow token is read-only by default, Actions cannot approve PRs, and runs from outside contributors wait for the maintainer's approval. `zizmor` audits the workflow files in CI.
- The PR reviewer runs on `pull_request_target`, so the workflow, `REVIEW.md` and `AGENTS.md` come from main and a branch cannot reach its token. It reads the PR's files and never runs them. Forks get no review run.
- Secret scanning with push protection, Dependabot alerts, CodeQL, and private vulnerability reports (`SECURITY.md`) are on.
- Protected paths now include `REVIEW.md`, `SECURITY.md`, `go.mod` and `go.sum`, so a new dependency needs the maintainer.
- The nightly acts on GitHub as the `denisraison-factory` GitHub App (installed on this repo only; contents and pull requests, no workflows permission), with one-hour tokens from `gh-token` and its key in agenix. So the bot cannot touch `.github/workflows/`, push to main, approve or merge, and `scripts/guard` fails any protected path in its PRs.
- Code owners: the maintainer on every path (`* @denisraison`), so no bot approval can merge anything. `scripts/guard` runs from main, never from the PR, counts a renamed file as changed, and matches authors by numeric id. Its protected-path result is its own `protected-paths` check, red whenever anyone but the maintainer or Dependabot touches a protected path.
- Only collaborators can comment or open PRs and issues (an interaction limit, until 14 Jun 2027). Feedback reaches the worker only through `scripts/nightly-feedback`, which keeps the maintainer's and the PR reviewer's comments and drops everyone else's in code. `scripts/nightly-publish` checks branch names before any use, so text from the worker never becomes a command on the host.
- The PR reviewer has no shell: the diff is saved to a file before it starts, its tools are read, search and inline comments, its subprocesses get a scrubbed environment, and agent config in the PR's copy is deleted before it reads it.
- Open gap, being closed (15 Dec): the nightly host agent still runs as the maintainer's Unix user, so it can reach their own `gh` login, which is admin with a pull-request bypass. GitHub's rules do not hold against that login. The fix is a `factory` Unix user holding only the bot's key, with its own Paseo daemon so runs stay visible.

### 6. Review levels

| Level | Who | What it does |
| --- | --- | --- |
| 0 | Code | Types, lint, tests, protected-path guard, security scans. No model. |
| 1 | The implementing agent | A self-review skill before opening the PR. Cheap, catches the obvious. |
| 2 | A fresh agent, no history | Gets the spec, the diff and a checklist, never the author's reasoning. Each finding is checked against the code, then split into blocking and non-blocking. At most 3 fix loops (Anthropic Code Review, Cursor Bugbot, PostHog's reviewer swarm). |
| 3 | A scope judge | Did the change do only what the spec asked? Spotify's judge vetoes about a quarter of sessions, mostly for going beyond the prompt. |
| 4 | A different vendor (Gemini through agy) | Contested: one study found a fresh same-model session beat a second vendor on code, another found a second vendor raised coverage from 34% to 57%. Measure it on our own PRs before keeping it. |
| 5 | The maintainer on a phone | Reviews evidence, not diffs: what changed, test output, the red/green proof, a recording for anything visible, the reversibility line. |

How it runs today: levels 1 and 2 happen in the VM before a PR exists (`simplify`, `code-review --fix`, `security-review`, then a fresh Sonnet session with only the repo, the diff and `docs/reviewer.md`). On GitHub, CI, then the PR reviewer (`.github/workflows/review.yml`, Sonnet, quiet unless `REVIEW.md`'s bar is met, inline comments). The host feeds its comments back to the worker, at most two rounds a night. Every review follows `REVIEW.md`.

**Auto-merge, earned:** off for now. Each PR that would have passed (CI green, no Important comment, no protected path, no open question) gets the `would-auto-merge` label. Once 10 labelled PRs in a row merge and none needs a revert or a fix within 14 days (our own backtest's definition), the maintainer decides whether to turn auto-merge on for those PRs.

Why level 5 stays: three Claude 5.5 models reviewing 90 agent patches each accepted at least 45% of the plausible-but-wrong ones. An AI reviewer is never the only gate.

### 7. Running it on a subscription

- Usage comes in two windows, a 5-hour rolling one and a weekly cap. Run jobs one after another and track both limits, not only the 5-hour one.
- Paseo schedules or Claude Code scheduled tasks start runs. Questions and the morning summary (merged, waiting for the maintainer, blocked, quota left) show in Paseo. No Telegram at first; add one ping only for a question that blocks work, and only if questions sit unanswered too long.
- Everything is logged with tools we already have: each task is a branch and a PR on GitHub (CI results, review, merge, later reverts), and each agent run is a Paseo session with its full transcript. No custom log: our own backtest reads the PR history, so the factory is measured by the product. Spec and check changes come only from the maintainer, on main; a CI guard flags protected paths and fails a branch that removes tests.
- Billing risk: Anthropic said scripted `claude -p` would move to separate credits, then paused it (support page, 30 Oct 2026). Keep the runner swappable.

### 8. Learning loop

- Every mistake becomes a check, not a new line of instructions (Huntley's "signs", OpenAI's golden principles).
- Keep the rules file short. An ETH study found LLM-written context files lowered success and raised cost by over 20%. Prune by removing a rule and rerunning a real task; the `eval-agent-rules` skill already does this.
- Agents propose rule changes; the maintainer approves them.

## Format: Open Factory Spec

Warp published the [Open Factory Spec](https://github.com/warpdotdev/open-factory-spec) on 9 Dec 2026 (MIT, v0.1): a factory as files in a repo. It maps onto the layers above:

| Spec part | Our layer |
| --- | --- |
| `blueprint` stages, transitions, human `gates` | 1 intake (spec gate), 3 build, 6 review levels |
| `workers/` with their own model or harness | review levels 2 to 4 (a Gemini worker is one line) |
| `runners/`, `networkPolicy: {}` denies egress, secrets by name only | 2 the box |
| `automations/` with cron triggers | 7 running it |
| `scorers/` (LLM judge, at least two labels, a passing score) | level 3, and the calibrated judge |
| `benchmarks/` pinned to commit SHAs | the `bench` idea, replaying past tasks |

Plan: write our factory in this format and run it on our own boxes and Paseo, not Warp's cloud. The spec allows other runtimes.

What it does not cover, and we add: level 0 checks in code (its gates are human and its scorers are models), checks the agent cannot see or edit, protected paths, and subscription limits. Its transitions are judged by an agent in plain words, and the foreman "can still adapt if a request asks to skip a step", so a gate that must hold needs a check in code behind it.

## From Factory (factory.ai)

Notes: [factory-ai.md](../notes/factory-research-2026-12-13/factory-ai.md). Factory runs about 99% agent-written PRs (their own figure, one week) and is the closest to what we want.

- **Workstreams, not missions.** A listener checks for work every 30 minutes, dedupes, writes a spec for approval, then opens and looks after the PR. Their big up-front missions failed: review at every milestone grew one from about 60 features to over 200. For us: a standing workstream per job ("next task from the spec", "flaky tests"), the human gate at the spec.
- **An autonomy ladder earned by numbers.** Level 1 pauses at spec, PR and merge; level 4 auto-merges. A workstream moves up only when its regret-free merge rate (merges that never need a revert or follow-up fix) beats human PRs. We start every workstream at level 1, and our own backtest is the number that moves it up.
- **A daily regret trace.** An agent reads reverts, hotfixes and new errors and traces each to the PR that caused it. This is the backtest's bad-merge detector run every day on our own repo.
- **Weekly review-comment mining.** Which review comments did authors act on? Those become review guidelines, and repeated ones become level 0 checks.
- **A CI steward with budgets** ([droid-action](https://github.com/Factory-AI/droid-action), open source). Config read only from the default branch, a cap on fix attempts and runs per PR, protected paths enforced after the run (changes reverted, job fails), never pushes to main. Copy the shape for our CI loop.

## Open standards to build on (checked 14 Dec 2026)

| Standard | What it is | Use |
| --- | --- | --- |
| [Open Factory Spec](https://github.com/warpdotdev/open-factory-spec) | Warp, MIT, v0.1: the factory as files | Our factory definition |
| [AGENTS.md](https://www.linuxfoundation.org/press/linux-foundation-announces-the-formation-of-the-agentic-ai-foundation), [Agent Skills](https://agentskills.io/), MCP | All three now at the Linux Foundation's Agentic AI Foundation | Already used; keep rules and skills in these formats |
| [Agent Trace](https://github.com/cursor/agent-trace) | Cursor, RFC v0.1, CC BY 4.0: which lines came from AI or a person, linked to the conversation. Backed by Cognition, Cloudflare, Vercel, Jules, Amp, OpenCode | Our agents write it; the backtest reads it for the agent or human split instead of guessing from branch names |
| `Assisted-by:` commit trailer | Used by LLVM, Fedora and others; the kernel's position is disputed | A second author signal for the backtest |
| [DORA change fail rate and rework rate](https://dora.dev/guides/dora-metrics/history/) | The delivery metrics CTOs already know; rework rate added in 2024 | Report the bad-merge rate in DORA terms, per PR |
| in-toto and SLSA attestations | Signed records of how an artifact was made; no ratified AI extension yet ([TODO Group](https://todogroup.org/blog/2026-07-14-verifiable-provenance-ai-assisted-contributions/)) | Later: a signed "how this PR was verified" record |
| [OpenTelemetry GenAI agent spans](https://opentelemetry.io/docs/specs/semconv/gen-ai/gen-ai-agent-spans/) | In development, nothing specific to coding agents | Later: run logs |

No standard links a merged PR to the revert or fix it later needed. Agent Trace covers who wrote it, DORA covers deployments, Factory's regret trace is internal.

## What not to do

- **Don't build the factory before the product.** Hashimoto runs one agent at a time, uses overnight runs only for research and triage, and turns notifications off. Human attention is the limit, not agent hours.
- **Don't run many agents at once yet.** People report a median of about 3 parallel sessions before they become the bottleneck (Kiro Crew's plateaus).
- **Don't trust a green CI on its own.** Agent PRs fail CI more often, and green can mean the tests were weakened.
- **Don't let agents rewrite their own rules unattended.**

## What nobody has solved, and why it matters for the product

Across the five research files, the same gaps keep coming up:

1. Nobody publishes how often a "low risk" call was wrong, with a denominator.
2. Nobody has a measured defect rate for merges without a human. The best audit gives only a lower bound.
3. Nobody has measured how good review on a phone is.
4. Nobody paces unattended work against a weekly subscription limit.
5. Nobody proves a rules change helped.

The first three are what the review backtest measures. Running our own factory gives us a fourth public repo for the backtest, with agent-written PRs, and a weekly story.

## Build order, if approved

1. After the labels and the spec: a box for this repo with egress allowlist and host-side secrets (adapt the devbox pattern).
2. Level 0 checks plus the protected-path guard and security hooks, before any agent writes code.
3. One nightly agent, one task at a time, levels 1, 2 and 5. Morning summary in Paseo.
4. After two weeks of numbers: add levels 3 and 4 and measure whether they catch anything levels 1 and 2 missed.
