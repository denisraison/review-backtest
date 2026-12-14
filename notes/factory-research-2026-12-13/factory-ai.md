# Factory (factory.ai, now also factory.com): research for the review backtest and our solo factory

Date: 2026-12-13. Sources: the Luke Alvoeiro talk transcript (local radar db, episode 2037, segment ordinals quoted as [seg N]), Factory docs (docs.factory.com, the old docs.factory.ai redirects there), Factory news posts, and the Factory-AI GitHub org. Items marked VENDOR CLAIM come from Factory about itself and are not independently measured. The transcript is auto-generated: "Android" in seg 23 is clearly "Droid", "work stream" is "workstream", "hell-climbing" is "hill-climbing".

## 1. The talk: "Earning Autonomy: From Missions to Workstreams"

Luke Alvoeiro (leads the core agent team at Factory), AI Engineer, 2026-12-12, https://www.youtube.com/watch?v=PEkRWqhBbl4. Every number below is a VENDOR CLAIM.

### Thesis
- Teams that do best ramp autonomy one checkpoint at a time, not "hand over the most work on day one" [seg 0].
- "you standardize the process, not the output" [seg 2]. Every signal (a Sentry alert, a Slack idea) goes through the same stages.
- The "lights out" factory is not what Factory sees in the field: "The best ones aren't set up like that. They're built around people instead." [seg 3]

### Why Missions failed (their words, April 2026 product)
Missions: describe a goal, argue with the orchestrator, approve a plan, it runs for days or weeks [seg 4]. Three complaints [seg 5-7]:
1. It assumed you plan everything up front and then do not interrupt: "Missions didn't really like ask you any questions or or provide like an interactive surface" [seg 5]. Fit migrations and big features, not most work.
2. Cost and time. Adversarial review was added at every milestone boundary, which "grew the scope of that mission from something like 60 features to over 200" [seg 6]. Token bill and timeline grew to match.
3. "Missions were keeping their context to one person" [seg 7], so the team could not build on what it learned.
Also a failed intermediate design: "we tried making like this DAG, very complex system of agents composed together by like these very like strong rules, and it didn't really work... it was too rigid, and as a result, it was too expensive to run, and it didn't generalize well." [seg 13]

### How a Workstream works
- Definition: "a standing goal with a team of agents to support it. It has this goal, it has an identity, an environment that it runs on, and memory." [seg 14]
- Identity: runs as you with your access; "When it outgrows one person, it can be moved to a service account with its own credentials." [seg 14]
- Orchestrator = "a scheduler in an OS" [seg 15]. No fixed graph. Instructions are short: "delegate first, give each agent an area of ownership, and then for tasks that can fall into an existing area of ownership, delegate to those." [seg 15] Agents report back when finished, blocked, or when the plan changes.
- It learns your intake habits and sets up listeners: "maybe bugs are coming from two Slack channels. So here it can set up an intake and a triage listener. Every 30 minutes it can go in and pull in those reports from those channels, dedupe them against, you know, existing linear issues or sentry sentry alerts that already exist, and then weigh each of those against the work stream's goal." [seg 16] (Cadence: 30 minutes. Dedupe: against existing Linear issues and Sentry alerts. Relevance: scored against the workstream goal.)
- Spec gate: "The output of triage is a spec that you review... before any code gets written." [seg 17]
- Shepherding: "Once you approve a spec, the same worker opens a PR, stewards it until it's merge ready, and then make sure that, you know, review comments and CI are passing." [seg 17]
- Shared file system for memory, versioned skills and findings; agents watch teammates' PRs and the review comments they get, and fold that into memory and skills: "So what what agent learns others can use and nothing starts cold." [seg 19-21] For investigations it fans out dozens of agents that each write findings to the shared folder and the orchestrator merges them [seg 21].
- Compute: "environments", reusable sandbox definitions (repos, tools, dependencies), one control plane, can run in the customer's VPC [seg 11-12]. Also "programmatic tool calling" (the model writes a small program that runs many tool calls): 150 Linear tickets moved is "like 30 inference requests, a million tokens" the normal way versus "60k tokens" as one program [seg 9]. VENDOR CLAIM.

### The autonomy ladder
- "each one of those stages actually maps to an autonomy level" [seg 18].
- "At L1, the work stream pauses for human review at the spec creation, at the PR, and before hitting merge. But you know, as you level up that the those levels of autonomy, you can get to L4 where you're auto merging everything by default. The owner gets to set the level, but the confidence to raise it comes from watching the work." [seg 18]
- "when proposed changes are accurate or PRs consistently merge at the quality that you'd expect, that's actually your cue to move to the next checkpoint." [seg 19]
- Only L1 and L4 are described. L2 and L3 are not defined in the talk; reasonable reading is the checkpoints between (spec approval dropped, then PR review dropped), but that is our inference, not stated.
- The docs use a different, per-session scale (Off/Low/Medium/High, about which commands run without a prompt). The workstream L1-L4 ladder is not in the docs we searched (see section 2).

### Merge gates, risk judge, "policy from main"
- Barrier between implementation and merge is "platform level validation. Every PR gets code review, security review, and dedicated QA and the live preview. And so once every review threat is resolved, a risk judge then goes in and decides whether it's safe to approve or not. The judge gets the exact diff and a checkout of the RAM [sic, repo] so it can like build and test it. Uh but ultimately it reads its policy from our mainline branch so that the change can't rewrite the rules that it's being judged by." [seg 22]
- So: gates in order = code review, security review, QA with live preview, all threads resolved, then risk judge. Judge input = exact diff plus a full checkout it can build and test. Judge policy = read from main, never from the PR branch.
- No scoring scheme, thresholds, or rule list for the judge is given in the talk.
- Feedback loops [seg 23]: weekly, a Droid mines review comments, finds which ones authors acted on, and turns them into review guidelines. Daily, Droids "analyze reverts, hot fixes, new century [Sentry] errors, for example, and traces them back to the PRs that that cause them. And so that also is a signal into this same loop."

### Regret-free merge rate: exactly what is said
> "What we're really hell-climbing on here is the regret-free merge rate, the share of changes that merge and never need a revert or follow-up fix. We measure it for Droid-written and human-written PRs side by side." [seg 24]
> "it's the same way that we let like self-driving cars onto the road... We only uh did so once they crashed less often than human-driven ones did. And so once AI-written changes break things less often than human ones, and you can actually measure that, then you can let them merge. And that's the bar for turning a work stream to L4." [seg 24]

What we can say it is: share of merged changes with no later revert and no follow-up fix. Regret = revert or follow-up fix. Traced to the causing PR by a daily Droid that reads reverts, hotfixes and new Sentry errors [seg 23]. Compared Droid-authored versus human-authored, side by side. Gate: AI rate must beat human rate to reach L4.

What the talk does NOT say (do not assume): no time window (our 14 days is our own choice), no confidence interval or sample size, no number for the rate itself, no description of how "follow-up fix" is detected beyond the daily Droid tracing, no mention of per-PR risk scoring feeding the metric, no policy that part of the PRs skip human review based on a bound. The comparison is "better than humans on average", not an upper bound on the bad-merge rate.

### Their production numbers (VENDOR CLAIM, one week in October 2026) [seg 26-27]
- About 800 PRs into their dev branch; "Droid wrote 99% of them and reviewed all of them."
- 52 percent of PRs come from workstreams.
- Fully autonomous examples: the Slack bug-report workstream merges 53 PRs per week; the flaky-test workstream about 40.
- Closing ask [seg 29]: write down your signals, pick the one that wastes the most time, give it to a workstream at L1, set up validation.

## 2. Docs and blog: what is a product, what is internal

Checked: llms.txt index (196 lines) and the full docs dump (about 6 MB) at docs.factory.com for "regret", "risk judge", "merge rate". Zero hits for all three. A web search for the exact phrases also found nothing. Conclusion: regret-free merge rate and the risk judge are described only in this talk. They are not documented product features we could find. Customers cannot buy them as named features today (or they are too new to be documented). Treat as internal practice, possibly shipping.

What is documented and sold:
- Workstreams (https://docs.factory.com/workstreams/overview.md): generally available on every plan. Orchestrator, agents, machines, shared folder, tasks, PRs tab, automations tab. Docs define it differently from the talk: "Hand a large project to an orchestrator", not the "standing goal with listeners" framing. Starts by conversation. Automations can be scheduled, Slack, GitHub or webhook triggered, with a 7-day success rate shown. The talk's intake and triage listener is an automation plus orchestrator in docs terms.
- Workstream PR auto-fix (https://docs.factory.com/workstreams/pull-requests.md): failed required checks, new reviews and comments, and merge conflicts are sent to the agent that owns the PR; on by default; pauses after an update limit (default 250). This is the "shepherd CI" part, and it is a real feature.
- Auto-merge (same page): per-PR switch, "merge an open PR as soon as its requirements pass". Plain GitHub-style auto-merge. There is no risk judge gating it in the docs.
- Missions (https://factory.com/news/missions-architecture, 2026-04-10, by Theo Luan): orchestrator writes a validation contract first (behavioural assertions), then features, milestones, fresh validator agents that exercise the system as a black box. Core argument: the implementer is worse at judging its own work than a fresh reviewer. Missions need High autonomy and, on individual plans, Extra Usage credits.
- Autonomy Level (https://docs.factory.com/autonomy-and-safety/auto-run.md): Off, Low, Medium, High, set by command risk level (low/medium/high). Orgs can cap a Maximum Autonomy Level. Permission rules with block over ask over allow. `droid exec` is read-only by default; `--auto low|medium|high` opens it up. Advice worth copying: "choose the lowest `droid exec --auto` level that allows the workflow to complete".
- Droid Exec (headless, https://docs.factory.com/droid-exec/overview.md) and Execute API: CI-friendly, JSON-RPC stream. Recipes: lint autofix across a codebase, imports, error messages, weekly dependency and secret scan, nightly docs and tests.
- Code review (https://docs.factory.com/automations/code-review-ci.md): `/install-code-review`, GitHub Action `Factory-AI/droid-action`, also GitLab, Bitbucket, Azure DevOps. Review depth, optional security review (STRIDE). Commands `@droid review`, `@droid fix`.
- Code review benchmark (https://factory.com/news/code-review-benchmark, 2026-04-29, VENDOR CLAIM): 13 models, 50 real PRs from Sentry, Grafana, Keycloak, Discourse, Cal.com, each reviewed at least 3 times, human-curated golden bug set, LLM judge. GPT-5.2 and Opus 4.6 about 60% F1 at $1.25 and $3.11 per PR; cheap models Kimi K2.5 51.9% F1 at $0.41 per PR, MiniMax M2.7 at $0.15 per PR. "Cost explains only ~21% of quality variance." Useful numbers for our cost model.
- Agent Readiness (https://factory.com/news/agent-readiness, 2026-01-20; docs agent-readiness/overview): `/readiness-report` scores a repo on pillars and five levels (Functional, Documented, Standardized, Optimized, Autonomous); unlock the next level at 80% of the previous level's criteria. Level 3 is "the target". Example criteria: linter, type checker, unit tests, AGENTS.md, pre-commit hooks, branch protection, secret scanning, fast CI, flaky test detection. Public sample scores: CockroachDB level 4 (74%), FastAPI level 3 (53%), Express level 2 (28%). `/readiness-fix` remediates. A Python checklist of this is easy for us to copy.
- Hooks (https://docs.factory.com/harness/hooks.md): deterministic shell commands at lifecycle events, blocking hooks, org-managed hooks, work in `droid exec`. Same idea as Claude Code hooks. Docs recommend hooks plus permission rules plus sandbox as defence in depth.
- Agent Effectiveness (https://factory.com/news/agent-effectiveness, 2026-08-13, Enterprise only): links sessions to cycle time and shipped PRs. Cycle time, not regret.
- Signals (https://factory.com/news/factory-signals, 2026-01-23): LLM judges classify sessions for friction and delight, and "when friction crosses a threshold, Droid fixes itself". It is session quality, not merge quality. Note a search summary quoted an "autonomy ratio" (share of merged work done end-to-end by agents) from Factory's site; we did not verify it first hand.
- Factory 2.0 / software factory (https://factory.com/news/software-factory, 2026-06-15): the pitch is signals in, planned changes, built, tested, reviewed, shipped, monitored, loop. It names "An incident correlates with the PR that caused it." That is the closest published statement to the regret tracing.

Pricing (https://factory.com/pricing and docs pricing pages, read 2026-12-13): Free $0 (bring your own inference, e.g. sign in with ChatGPT or Copilot, own API keys). Pro $20 per month. Plus $100 per month (about 5x Pro usage). Max $200 per month (about 10x Pro usage). Teams $60 per month per team plus $40 per month per individual, up to 10 seats. Business and Enterprise: contact sales (SSO, audit log, ZDR, and for Enterprise an "Agent-readiness Improvement Program", on-prem option). Usage is metered by rolling 5-hour, 7-day and 30-day limits; Extra Usage is prepaid credit, $10 minimum. There is a "Link Anthropic billing" doc for paying Anthropic directly for supported requests, but Factory does not run on a Claude subscription for us; we would pay Factory or use our own keys.

## 3. Open source at github.com/Factory-AI (stars read 2026-12-13)

| Repo | Stars | What it is | Reuse for us |
| --- | --- | --- | --- |
| droid-action | 72 | GitHub Action: `@droid fill/review/security/fix`, plus CI Steward (retries flaky jobs, summarises failed logs, optional auto-fix commit). Not licensed in the API (no SPDX shown). | Copy the CI Steward design, not the code (it needs a Factory key). See below. |
| droid-code-review | 56 | Older review Action, MIT, deprecated in favour of droid-action. | Nothing. |
| eslint-plugin | 292 | Their custom lint rules, Apache-2.0. README says do not import it, copy the ideas; "All code in this repository is fully AI-generated"; not maintained. | The idea, see below. JS-only, we are Python. |
| factory-plugins | 135 | Official plugin marketplace (core, droid-control, security-engineer, typescript, debugging, code-review, droid-evolved, autoresearch). | Skills to read: `follow-up-on-pr`, `create-pr`, `autoresearch`. |
| vfs | 20 | Rust SQLite-backed virtual filesystem for agents, copy-on-write sandbox over FUSE/NFS, `vfs branch`, `vfs pack`/`adopt` to move a live session to another machine, history and revert. Beta. | Too heavy. Idea of fork-and-compare only. |
| legacy-bench | 24 | Benchmark on COBOL (46%), Java 7 (32%), BASIC, C89, Fortran, assembly; Harbor task format with a hidden verifier per task; only 10 public sample tasks. Apache-2.0. | Not relevant to the backtest. The task layout (instruction, environment, oracle solution, tests) is a good template for our own held-out check. |
| factory | 126 | The CLI's public home: issues, install scripts. Source is closed ("All rights reserved"). | Nothing to copy. |
| skills | 13 | Two example skills (`code-review`, `security-review`) and a `template/`. MIT. | Skim the code-review skill structure. |
| droid-sdk-python | 9 | Async Python SDK wrapping the `droid` CLI: `run()`, `Session`, typed immutable results (`RunSuccess`, `RunInterrupted`, `RunFailure`), structured output with Pydantic. Apache-2.0. | The result-type shape is a nice pattern (failures as values, not exceptions). We would not use it, it needs Droid. |

Details worth knowing:
- eslint-plugin rules (24 rule dirs, each with README, index.js, test): file organisation (enums in `enums.ts`, types in `types.ts`, constants, errors, test utils), naming and exports (filename must match export, no exported string union types), tests (`require-test-files`, colocated tests, jest mock hygiene), logging (`structured-logging`, `no-log-exception-with-throw`), API routes (middleware, strict schemas), React (`no-use-effect-in-hooks`, no dynamic styled components). Why (from "Using Linters to Direct Agents", https://factory.com/news/using-linters-to-direct-agents, 2025-09-05): make code grep-able and glob-able, enforce architectural boundaries, turn AGENTS.md prose into machine checks; "Achieving 'lint green' becomes the definition of 'Done'"; start rules as warnings, then promote to errors; rules double as a migration engine with autofix.
- Are the error messages written to teach agents? Mostly no. We read three: "TypeScript file X is missing a corresponding test file Y", "Do not use {{hookName}} inside custom hooks. Side effects should be managed by the components that use the hook, not by the hook itself.", "Exported string union types are not allowed. Define an enum in enums.ts instead." They state the rule, and some say the fix. The teaching lives in a per-rule README with rationale and incorrect/correct examples, which an agent can read on demand. So the pattern is: short message with the fix, plus a README per rule.
- CI Steward config (droid-action README): `.github/droid-ci.yml` is read "from the repository's default branch, never from the pull request, so a branch cannot grant itself auto-fix or clear its own protected paths". That is the same "policy from main" principle as the risk judge, and it is written down in a public repo. Also: budgets (`max_retries`, `max_fix_attempts`, `max_runs_per_pr`), `fix.protected_paths` enforced after the run by reverting changes and failing the job, and `fix.scope` enforced by withholding editing tools, not by asking in the prompt. Does not run on fork PRs.
- A GitHub detail from the same README: a push made with `secrets.GITHUB_TOKEN` does not start a new workflow run, so an auto-fix commit would sit under stale failing checks. Use an App token.

## 4. Overlap with the review backtest

Honest read:
- Factory has the idea of the metric and the gate, internally. The talk defines regret as "revert or follow-up fix", traces it to the causing PR daily, compares agent PRs to human PRs, and makes beating humans the bar for L4 [seg 23-24]. That is the same core as our bad-merge definition (revert within 14 days, or a later fix PR naming the earlier PR).
- They did not publish: a time window, sample sizes, a confidence bound, the actual rate, how the risk judge scores a PR, or any replay of history. The docs have no trace of either feature (searched 6 MB). So we cannot say they will or will not ship it.
- Likely to ship: a regret-free merge rate dashboard inside Factory Analytics, since they already have Agent Effectiveness and an "incident correlates with the PR that caused it" line. It would be locked to Factory customers and, on current evidence, to PRs made through Factory, measured forward in time.
- Where our room is:
  1. Backtest, not live tracking. We replay a team's existing merged history on day one, with no agent installed. Factory's version needs months of running to find out. This is the "can we trust skipping review here" answer before adoption.
  2. A 95% upper bound on the bad-merge rate. Factory says "better than humans on average". With small repos (dozens of bad merges at best, often fewer), an average comparison is noise and an upper bound is honest. We found no sign of anyone publishing this.
  3. Plain, inspectable rules rather than an LLM risk judge. Theirs is a model with a checkout; ours is auditable and cheap, and can be run as a pre-filter in front of such a judge.
  4. Open source and vendor neutral, works on any team's history, not only Factory's.
  5. The "share of PRs that could have skipped review" output is a concrete decision number for moving up their L1 to L4 ladder. Their ladder says confidence "comes from watching the work" but does not say how much watching is enough. That is our gap to fill.
- Risk to our plan: the 14-day window and "fix PR naming the earlier PR" detection are our assumptions. Factory's daily Droid reads reverts, hotfixes and Sentry errors, i.e. it also uses production error signals we do not have. Our metric will undercount regrets that never produce a revert or a named fix PR. Say so in the report.

## 5. Copy this month (at most 6, solo factory on one Claude subscription)

1. Autonomy ladder per loop, with the rate as the gate. Run each recurring agent loop at L1 (human approves spec, PR, merge), and only drop a checkpoint after our own backtest shows the bad-merge upper bound is acceptable on its PRs. Effort: a config field and one number per loop.
2. Policy from main. Keep review rules, protected paths, and budgets in a file read from the default branch, never from the PR under test; fail the run if the PR touches it. Cost: a few lines in CI. (Source: droid-action CI Steward and talk [seg 22].)
3. A CI steward loop. On failure, retry flaky jobs, summarise failed logs, optionally push a focused fix with hard budgets (max retries, max fix attempts, max runs per PR) and a scope enforced by withholding edit tools rather than by prompt. Do it as a Claude Code headless run with a GitHub App token, not `GITHUB_TOKEN`.
4. Weekly "review comments to guidelines" job. Mine PR review comments the author actually acted on and fold them into the repo's AGENTS.md or review rules [seg 23]. Cheap, runs once a week, and gives the backtest rules a source of real signals.
5. Daily regret trace. A small script (not an agent) that lists yesterday's reverts and fix PRs, links each to the causing PR, and appends to a log. It is the live twin of the backtest and gives us our own regret-free rate for agent PRs versus our PRs from day one.
6. Lint-green as Done, plus a readiness checklist. Encode our conventions as ruff and custom checks with a README per rule and fix-telling messages; start rules as warnings, promote to errors; and score our repo against the Agent Readiness levels (80% of the previous level unlocks the next) as a one-page checklist.

Not worth copying now: workstream environments and VPC sandboxes, programmatic tool calling (we do not control the harness), vfs, the Factory benchmarks, Missions-style adversarial review at every milestone (their own admission is that it ballooned cost from about 60 to over 200 features [seg 6]).
