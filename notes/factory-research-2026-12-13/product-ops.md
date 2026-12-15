# Product, ops and the human: everything around the code in a 24/7 agent factory

Research date 2026-12-13. Primary sources fetched and read unless marked "snippet only" (search result text, page not read). Numbers are as the source reports them; self-reported unless noted.

## A. Intake, specs, and not building the wrong thing

### 1. Spec is the source of truth, plan is disposable (Ralph)
- **Practice:** Write one markdown spec per topic in `specs/`. A planning pass diffs specs against code and writes `IMPLEMENTATION_PLAN.md`. A build loop does one task per iteration in a fresh context. When the plan goes stale or Ralph circles, delete the plan and regenerate it from the specs.
- **Who:** Geoffrey Huntley. https://github.com/ghuntley/how-to-ralph-wiggum and https://ghuntley.com/loop/
- **Solves:** Drift and confused state. The plan file on disk is the only shared state between iterations, so a bad plan costs one planning run, not a rescue.
- **Numbers:** None. The README says regeneration is "cheap compared to circling".
- **Solo fit:** Yes today. A bash `while` loop around `claude -p`, plus two prompt files. Needs a sandbox because it runs with permissions skipped.
- **Evidence:** Opinion plus the author's reported use. No benchmark.

### 2. Human approves a spec before any agent writes code (brainstorm, spec, plan gate)
- **Practice:** The agent interviews you, plays back its understanding, shows the design in chunks short enough to read, and only after you approve does it write a task plan with exact file paths and verification steps. Work then runs in a git worktree, one fresh subagent per task, review after each.
- **Who:** Jesse Vincent, superpowers. https://github.com/obra/superpowers . Every's compound engineering does the same with `/ce-brainstorm`, `/ce-plan`, `/ce-work`. https://github.com/EveryInc/compound-engineering-plugin
- **Solves:** Building the wrong thing well. A wrong assumption is cheapest to fix in a document.
- **Numbers:** Every says about 80% of effort is planning and review, 20% execution (README and https://every.to/chain-of-thought/compound-engineering-how-every-codes-with-agents). superpowers page has no outcome numbers and says it has no usage visibility; its star count (337k) is not evidence of effectiveness.
- **Solo fit:** Yes, install the plugin. Cost is your attention at the spec gate, which is the point.
- **Evidence:** Opinion and self-report. No controlled measurement found.

### 3. A spec can pass every check and still be wrong
- **Practice (a warning, not a fix):** Specs and acceptance criteria catch misunderstandings, not wrong products. Teams report cases where every acceptance criterion passed and the system was still wrong, and that specs go stale as soon as someone patches code directly. Suggested mitigation: tie each spec to a test and fail CI when the link breaks.
- **Who:** Practitioner posts, secondary. https://www.augmentcode.com/blog/what-spec-driven-development-gets-wrong , https://www.scrum.org/resources/blog/spec-driven-development-isnt-waterfall-unless-youre-using-it-way (snippet only)
- **Solves:** Overconfidence in spec-first flows.
- **Numbers:** None.
- **Solo fit:** The test-linked spec idea is cheap. Nobody shows it prevents building the wrong product, only the wrong implementation.
- **Evidence:** Opinion.

### 4. Issue tracker as the intake queue: delegate, do not reassign
- **Practice:** Assign or "delegate" an issue to a coding agent. The human stays the owner, the agent produces a draft PR. Triage rules can auto-label and auto-delegate by condition. Linear's own cloud agent runs Claude Code or Codex on your existing setup; Cursor and others plug in the same way.
- **Who:** Linear docs, https://linear.app/docs/linear-cloud-coding-agent and https://linear.app/docs/assigning-issues (snippet only); Cursor, https://cursor.com/docs/integrations/linear (snippet only).
- **Solves:** One queue for humans and agents; ownership stays with a person.
- **Numbers:** None.
- **Solo fit:** For a GitHub-only solo repo, GitHub issues plus a Claude Code GitHub trigger (see 15) is the same shape with no new tool. Linear adds a tool to pay for and learn.
- **Evidence:** Vendor docs only.

### 5. Humans keep the product side: priorities, user feedback turned into acceptance criteria
- **Practice:** OpenAI's Codex team says humans set priorities, turn user feedback into acceptance criteria and validate outcomes. Agents handle the rest, and escalate "only when judgment is needed".
- **Who:** OpenAI, "Harness engineering", https://openai.com/index/harness-engineering/
- **Solves:** Gives a stable division of labour that survives high throughput.
- **Numbers:** About 1,500 PRs merged in five months, about 3.5 per engineer per day with 3 engineers, a million lines, about 1/10 the hand-coding time (their estimate).
- **Solo fit:** The principle yes. The numbers come from a funded team using the vendor's own model and tooling.
- **Evidence:** Reported in production, self-reported, no independent check.

### 6. Design and planning, not coding, become the bottleneck; fast generation invites wrong things
- **Practice (critique):** When agents write the code, the constraint moves to design, taste and priorities, which agents do not supply. Gas Town was not designed up front and accreted overlapping concepts; Yegge himself says design and planning "keep the engine fed".
- **Who:** Maggie Appleton on Gas Town, https://maggieappleton.com/gastown
- **Solves:** Names the failure: lots of tokens into a tangle of poor architecture.
- **Numbers:** Gas Town built in 17 days, about 75k lines, 2,000 commits; "thousands of dollars a month" in API costs (her figures).
- **Solo fit:** Avoid the full orchestrator. Copy the lesson: keep a written product intent file and refuse tasks that do not trace to it.
- **Evidence:** Opinion and one case.

## B. Long-running and looping agents

### 7. Initializer agent, progress file, JSON feature list with only a "passes" field
- **Practice:** First session sets up `init.sh`, a progress log, a feature list and a first commit. Every later session: read progress file and git log, start the dev server, run a basic end-to-end check, then do one feature, commit, update the log. The feature list is JSON because the model overwrites it less than markdown. Agents may only flip `passes`; deleting or editing tests is "unacceptable".
- **Who:** Anthropic engineering, https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents
- **Solves:** Declaring the project done too early, undocumented half-work, marking features done without testing, wasted startup time.
- **Numbers:** Over 200 features in the claude.ai-clone demo. Claude marked features complete without true end-to-end testing until told to use browser automation.
- **Solo fit:** Yes, a day to set up. Fits a Python review-backtest tool with a CLI-level end-to-end test.
- **Evidence:** Reported by the vendor on a demo project, not measured against alternatives. They list single versus multi-agent as an open question.

### 8. Fresh context each iteration, one task per loop, tests as the steering wheel
- **Practice:** `while true; claude -p < AGENT_PROMPT.md`, each run in a container, claims via lock files in `current_tasks/` synced through git. Test output kept short, errors tagged for grep, a `--fast` mode runs a deterministic 1% or 10% sample because the model has no sense of time. Later added CI because new features broke old ones.
- **Who:** Anthropic (Nicholas Carlini), C compiler project, https://www.anthropic.com/engineering/building-c-compiler
- **Solves:** Long unattended progress without an orchestrator.
- **Numbers:** 16 agents, nearly 2,000 sessions, about two weeks, about 2B input and 140M output tokens, just under $20,000, about 100k lines of Rust that builds Linux 6.9. All 16 agents hit the same kernel bug and overwrote each other until a GCC oracle split the task. At one point Claude ran `pkill -9 bash` and killed its own loop.
- **Solo fit:** Pattern yes, scale no. $20k is API cost, not a subscription. A solo version is one or two loops. Note the human did the hard part: spec, test design, oracle harness.
- **Evidence:** Reported, measured cost, author unsure about deploying unverified autonomous code.

### 9. Planners and workers, no integrator, tolerate a small steady error rate
- **Practice:** Root planner owns scope and does no coding; recursive subplanners; workers do one task and return a rich handoff (results, concerns, deviations). Failed designs: shared lock file, flat equal agents (became risk averse), an integrator/merge gate (bottleneck), requiring 100% correctness per commit (one error stalled everyone). Constraints like "No TODOs, no partial implementations" beat reminders; "20-100 tasks" beat "many tasks".
- **Who:** Cursor, https://cursor.com/blog/scaling-agents and https://cursor.com/blog/self-driving-codebases
- **Solves:** Coordination at hundreds of agents.
- **Numbers:** Twenty agents with locks ran at the throughput of about 1 to 3. Peak about 1,000 commits per hour, about 10M tool calls in a week, browser project over 1M lines. Cost not reported.
- **Solo fit:** Not at this scale on a subscription. Take the negatives: no shared lock files, no central merge gate, do not demand perfection per commit but run a final cleanup pass.
- **Evidence:** Reported by the vendor, own demos.

### 10. Orchestrator with a merge queue: it keeps main buildable, not good
- **Practice (critique):** Gas Town roles: Mayor, Polecats, Witness, Refinery (merge queue). At about 40 agents and 175 to 250 commits a day, a serial queue with a 30-minute build overflowed (queue past 100, then 166) and Yegge moved to landing 120 to 150 commits at once, losing attribution of failures. Danjou's fix: keep gating and return a specific failure to the agent that owns the diff.
- **Who:** Julien Danjou, https://julien.danjou.info/blog/steve-yegge-deleted-the-wrong-thing (his reading of Yegge's setup, not Yegge's own text). Gas Town overview: https://maggieappleton.com/gastown . Yegge's own post returned 403, so not read.
- **Solves:** Shows where merge throughput breaks.
- **Numbers:** As above. Danjou notes a red main is cheap only because Yegge is the only human on the code.
- **Solo fit:** Irrelevant until you have more than a few PRs a day. Then: per-PR branch plus required CI, never batch.
- **Evidence:** Opinion and reported.

### 11. Runs get longer, human attention does not: do not build the factory first
- **Practice (contrarian):** Ronacher found agent task time growing (P90 from about 2.5 minutes in Dec 2025 to 14+ minutes) while his daily prompts stayed flat at 120 to 190, and "human attention is the limiting factor". He started 141 repos in a year and kept 10 to 15. He argues for a "software atelier" (ambition and coherence, workshop first) before unattended factories, because an agent can satisfy a local goal while making the product worse.
- **Who:** Armin Ronacher, via https://aiweekly.co/alerts/ronachers-pi-audit-human-attention-caps-ai-code-gains (secondary summary). Talk: "Build the Workshop Before the Software Factory" (title only, not read). Blog: https://lucumr.pocoo.org/2025/12/22/a-year-of-vibes/ (not read).
- **Solves:** Warns against scaling output past review capacity.
- **Numbers:** As above.
- **Solo fit:** Directly applicable. Cap the queue by what you can review, not by what agents can build.
- **Evidence:** Measured on his own usage logs; summary is secondary, verify against his talk.

### 12. Run one agent, in short windows, and turn notifications off
- **Practice:** Hashimoto keeps the last 30 minutes of each day to start agents, delegates overnight only research, parallel exploration and issue/PR triage (reports, no replies), runs one agent at a time by choice, and disables agent notifications because context switching is expensive.
- **Who:** Mitchell Hashimoto, https://mitchellh.com/writing/my-ai-adoption-journey
- **Solves:** Protects attention; keeps overnight work low risk.
- **Numbers:** Agent running about 10 to 20% of a workday; most overnight tasks under 30 minutes.
- **Solo fit:** Yes, zero cost. It is the opposite of "24/7 building"; it treats overnight as triage and research.
- **Evidence:** Reported personal practice.

### 13. Parallel agents only for work whose review is cheap
- **Practice:** Run several agents in separate checkouts (fresh clones in /tmp, no worktrees). Good parallel tasks: research for proofs of concept, explaining code, small maintenance, carefully specified changes, and scouting runs you never merge. Review is the limit: he can land about one significant change at a time. YOLO mode only when malicious instructions cannot reach context.
- **Who:** Simon Willison, https://simonwillison.net/2025/Oct/5/parallel-coding-agents/
- **Solves:** Parallelism that does not add review load.
- **Numbers:** None.
- **Solo fit:** Yes.
- **Evidence:** Reported personal practice.

### 14. Steinberger: 3 to 8 parallel Codex sessions, ship code he does not read
- **Practice:** Many agent sessions, mostly in one folder, system designed so agents can compile, lint, run and validate themselves; he watches output streams and spot-checks.
- **Who:** Peter Steinberger, post at steipete.me/posts/2025/shipping-at-inference-speed (only secondary summaries read) and the Pragmatic Engineer interview, https://newsletter.pragmaticengineer.com/p/the-creator-of-clawd-i-ship-code
- **Solves / numbers:** Counts differ by summary (3 to 8 versus 5 to 10). One example: a Zig port in a single 5-hour run.
- **Solo fit:** The self-verification setup yes; "do not read the code" only if tests are strong. Note this conflicts with Ronacher (11) and Willison (13).
- **Evidence:** Reported, secondary sources only, verify before copying.

## C. Operations: observing, cost, quota, alerts

### 15. Cloud scheduled tasks and GitHub triggers on the subscription
- **Practice:** Claude Code scheduled tasks (formerly routines) run in Anthropic's cloud on a schedule, API call, or GitHub event, so they run with your laptop closed. Branches are `claude/`-prefixed; use branch protection to control pushes.
- **Who:** Anthropic docs, https://code.claude.com/docs/en/routines
- **Solves:** Overnight work without keeping a machine on.
- **Numbers:** They draw subscription usage like interactive sessions. Scheduled runs capped at 100 per hour per account, run-now and API fires 30 per hour per task, no overage on those caps; GitHub webhook events beyond hourly caps are dropped. Without usage credits, runs are rejected until the window resets. Minimum cron interval one hour (a third-party summary; I did not confirm in the doc). Research preview, limits may change.
- **Solo fit:** Yes, the cheapest way to run overnight on a subscription.
- **Evidence:** Vendor docs.

### 16. Cap each unattended run, and watch the weekly limit, not only the 5-hour one
- **Practice:** Use `claude -p` with `--max-turns` and `--max-budget-usd` and detect the budget-stop result in the JSON output. Subscription has a rolling 5-hour window plus a weekly cap; a long loop can exhaust the weekly cap while the 5-hour window keeps renewing. Track with `/usage` and local-log tools such as ccusage because the in-product display can lag.
- **Who:** Headless docs, https://code.claude.com/docs/en/headless ; limits explainers (secondary): https://alexcloudstar.com/blog/claude-code-usage-limits-2026/ , https://portkey.ai/blog/claude-code-limits . Flag behaviour from third-party guides, verify with `claude --help`.
- **Solves:** Runaway spend, silent quota burn.
- **Numbers:** Example from a guide: `--max-turns 40`, `--max-budget-usd 2`. Anthropic does not publish prompt counts; weekly promotions change limits (support article lists +50% weekly in Claude Code for 2026-05-13 to 2026-07-19, now past).
- **Solo fit:** Yes. I found no source that describes scheduling around the weekly cap with numbers. See Gaps.
- **Evidence:** Docs plus community.

### 17. Phone alerts only for exceptions, with approve/deny
- **Practice:** Hook the Notification event to ntfy for one-way pings; use the PermissionRequest hook for push notifications with Allow/Deny buttons. Treat the topic name as a secret. Anthropic also has Remote Control linking a session to the Claude app.
- **Who:** Community projects, https://github.com/coa00/claude-push , https://dev.to/felipeelias/perfect-claude-code-notifications-setup-with-tailscale-and-ntfy-1ii1 (snippets only, code not audited).
- **Solves:** Reviewing from a phone, alert on exceptions.
- **Numbers:** None.
- **Solo fit:** Yes, an hour. Tension with Hashimoto (12): permission pings are interrupts, so prefer sandbox plus pre-approved tools over frequent approvals.
- **Evidence:** Community, unverified.

### 18. Reports first: scheduled agents write issues, not code
- **Practice:** Agentic workflows are markdown files compiled to Actions, read-only by default, writes only through pre-approved "safe outputs" (open a PR, comment). PRs are never merged automatically. Start with comments, drafts, reports before enabling PR creation. Categories: triage, docs, code simplification, test improvement, quality hygiene, reporting.
- **Who:** GitHub Next, https://blog.github.com/ai-and-ml/automate-repository-tasks-with-github-agentic-workflows/ ; now GA per https://github.blog/changelog/2026-10-27-github-agentic-workflows-generally-available (snippet only).
- **Solves:** Safe, auditable morning digest (a daily repo status issue is their example).
- **Numbers:** Default Copilot cost 2 premium requests per run. Runs on Copilot billing, so it does not use a Claude subscription unless you configure another engine; I did not check.
- **Solo fit:** Yes for the pattern; copy it with a Claude scheduled task that opens one "status" issue a day.
- **Evidence:** Vendor, product docs.

### 19. Log everything, replayable
- **Practice:** Timestamped logs of all messages, actions and outputs let Cursor analyze and replay runs; Carlini logged each run to a file named by commit hash.
- **Who:** https://cursor.com/blog/self-driving-codebases , https://www.anthropic.com/engineering/building-c-compiler
- **Solves:** Debugging an unattended system after the fact.
- **Numbers:** None.
- **Solo fit:** Yes, trivial: tee each run to a log named by commit.
- **Evidence:** Reported.

## D. Learning loops and rules files

### 20. Every agent mistake becomes a permanent fix (the "sign" or harness change)
- **Practice:** After a failure, add a line to AGENTS.md, a hook, a script or a better tool, plus a way for the agent to verify itself. Huntley calls these "signs" and watches early loops closely to add them.
- **Who:** Hashimoto, https://mitchellh.com/writing/my-ai-adoption-journey ; Huntley, https://github.com/ghuntley/how-to-ralph-wiggum
- **Solves:** Repeat mistakes.
- **Numbers:** None.
- **Solo fit:** Yes, immediate.
- **Evidence:** Reported personal practice.

### 21. Compound step: review feedback summarised into prompts that live in the repo
- **Practice:** After review, the agent summarises the comments and stores them; `/ce-compound` writes to `docs/solutions/`, and planning checks that folder for similar solved problems. About 12 parallel review subagents with different focuses (security, performance, overbuilding).
- **Who:** Every, https://every.to/chain-of-thought/compound-engineering-how-every-codes-with-agents and the plugin README.
- **Solves:** Lessons survive across sessions and people.
- **Numbers:** Demo shows a learning from one session used 18 days later. No effect size.
- **Solo fit:** Yes, install the plugin.
- **Evidence:** Reported, no measurement; see 22.

### 22. Context files barely help and can hurt; keep them short and move hard rules into tests
- **Practice:** An ETH Zurich study found LLM-generated context files tended to lower task success and raised inference cost by over 20%; developer-written files gave at best small gains (versions of the paper differ). Recommendation: only minimal requirements such as specific tooling. OpenAI found one huge AGENTS.md crowded out the task, and moved to a roughly 100-line map into a `docs/` tree. If something must always hold, encode it as a test, hook or permission.
- **Who:** https://arxiv.org/abs/2602.11988 ; https://openai.com/index/harness-engineering/ ; Addy Osmani, https://addyosmani.com/blog/audit-your-agent-files/
- **Solves:** Rules bloat, self-written rules that quietly make things worse.
- **Numbers:** Over 20% extra cost (paper). Osmani cites: 42% of 100 repos show context bloat; Anthropic removed over 80% of Claude Code's system prompt for Claude 5 models with no measurable loss on internal evals (his claim; evals not public, I did not verify the Anthropic side). About 9% of byte-identical reruns changed outcome.
- **Solo fit:** Yes. Risk to the maintainer: agents that rewrite their own rules will inflate the file; gate rule changes by human review.
- **Evidence:** Measured (paper), plus reported.

### 23. Prune rules by removing them and rerunning a real task
- **Practice:** Archive, run `/doctor`, remove unused skills, MCP servers, stale rules and anything a linter enforces, then run a real task without them and repeat the run, since one pass is a smoke test. Check whether the exact failure the rule targeted returns. Repeat every few weeks. Rules added after one incident tend to be overfitted; generalise or delete. One write-up suggests dating rules.
- **Who:** Osmani audit post (above). Smaller practitioner posts (snippet only): https://flaviocopes.com/prune-agents-md.md
- **Solves:** Rule bloat, no evidence a rule works.
- **Numbers:** See 22. A claimed 60 to 70% compliance for files over 200 lines is from community benchmarks I could not verify; ignore it.
- **Solo fit:** Yes. The maintainer already has an eval-agent-rules skill that does this.
- **Evidence:** Opinion plus small studies.

### 24. Scheduled gardening agents: cleanup, doc gardening, quality grades
- **Practice:** The OpenAI team lost every Friday (about 20% of the week) to hand cleanup of AI slop, then replaced it with recurring Codex tasks that scan for deviations from "golden principles", update quality grades, and open small refactor PRs, mostly reviewable in under a minute and automerged. A doc-gardening agent opens fixes for stale docs. Custom lint errors carry remediation instructions for the agent.
- **Who:** https://openai.com/index/harness-engineering/
- **Solves:** Entropy: agents copy existing patterns including bad ones.
- **Numbers:** 20% of the week before automation.
- **Solo fit:** Yes for a weekly scheduled cleanup task; automerge only if CI is trustworthy.
- **Evidence:** Reported, self-reported.

## E. The human's job

### 25. Review the plan and the evidence, not every line; push review toward agents but keep a human on judgment
- **Practice:** OpenAI made human review optional and moved most review to agent-to-agent loops until reviewers are satisfied, with merge gates minimal, flaky tests re-run, "corrections are cheap and waiting is expensive" (they say irresponsible at low throughput). Human QA capacity became the bottleneck, so Codex got access to UI, logs and metrics, and can record a video of a bug reproduction. Willison reviews only what he specified himself in detail.
- **Who:** https://openai.com/index/harness-engineering/ ; https://simonwillison.net/2025/Oct/5/parallel-coding-agents/
- **Solves:** Review as the bottleneck.
- **Numbers:** Single runs over six hours, often overnight.
- **Solo fit:** Partly. For an open-source product with real users, keep human merge approval; use agent review as a first filter and demo evidence (screenshots, CLI output) in the PR.
- **Evidence:** Reported.

## F. What else a 24/7 factory needs

### 26. Open-source AI contribution policy and disclosure
- **Practice:** Ghostty requires disclosure of all AI use naming the tool, human involvement, and a vouch system for new contributors. Motivation was volume of unqualified AI contributions, not anti-AI stance. Copied by other projects. Relevant because the maintainer's own repo will receive agent-written PRs and may receive others'.
- **Who:** https://raw.githubusercontent.com/ghostty-org/ghostty/main/AI_POLICY.md (snippet only), pretix copy https://docs.pretix.eu/dev/development/contribution/ai.html
- **Solo fit:** Yes, one file.
- **Evidence:** Policy, in production.

### 27. Dependency updates, releases, changelogs, licensing, incidents: no source found
- I found no 2025 to 2026 primary source on agent-run dependency updates, release automation, changelogs, licence or copyright handling of AI-written code, or incident response for an agent factory. Closest: GitHub's "continuous documentation" and "quality hygiene" workflows (18) and OpenAI's doc gardening (24). Treat the rest as unresearched; do not infer practices from absence. Likely sensible, unsourced: let Dependabot or Renovate open PRs and have the CI plus agent review gate them; sign releases by hand.
- **Evidence:** None.

## Safety notes seen across sources
- Huntley: the loop runs with permissions skipped, so the sandbox is the only security boundary; give it only the keys it needs.
- GitHub: read-only default and network isolation against prompt injection.
- Carlini: the agent killed its own loop with `pkill -9 bash`. (the maintainer's memory already notes never to pkill by pattern.)

## Gaps (nobody seems to have solved)
1. **Scheduling around subscription weekly limits.** Sources explain the 5-hour and weekly caps and cap flags, but none shows a controller that paces unattended work to a weekly budget or degrades gracefully (cheaper model, fewer tasks) as it runs down.
2. **Deciding what to build without a human.** Specs catch wrong implementation, not wrong product. No evidence of agents choosing priorities from user feedback or analytics that holds up; OpenAI still keeps humans on priorities. Kill dates for experiments: I found nothing.
3. **Review that is not the human.** Danjou: a merge queue keeps main buildable, not good, and "nobody has answered" the review half. Agent-to-agent review is claimed by OpenAI but unmeasured outside it.
4. **Proving a rules change helped.** The ETH study shows context files can hurt, and reruns vary about 9% on identical input, yet no one runs routine evals on each rule change; pruning is manual and advice is mostly opinion.
5. **Long-run drift and attribution.** Cursor needed fresh restarts and judges; Carlini saw new features break old ones; Ronacher says an agent can satisfy local goals while harming the product. No agreed metric for "the product got worse overnight".
