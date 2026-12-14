# PR review when agents write most of the code

Researched 2026-12-13. Source quality note: almost every number below is self-reported by the company or by a review-bot vendor. "Evidence" says which. I could not open the Vercel post itself (404 on every fetch, WebFetch only), so Vercel details come from search summaries of that post and are marked.

## A. Levels of review: who reviews

### 1. Never let the author agent be the only reviewer
- **Practice:** The agent that wrote the code does not review it. A separate agent, fresh context, reviews. PostHog's example is a `qa-swarm` of four reviewer agents (QA, security, a named engineer's style, an XP reviewer) plus a `review-triage` skill that sorts findings into actionable / nit / ambiguous, in an outer loop of up to 3 rounds.
- **Who:** PostHog, Paul D'Ambra. https://posthog.com/newsletter/code-review-tips
- **Catches:** the author's blind spots; "agent explanations can be convincing but wrong, and running the code often reveals errors the agent never reasoned about."
- **Numbers:** loop cap of 3 rounds. PostHog warns multi-agent loops are token-expensive. D'Ambra estimates ~60% of his token spend goes to CI and review toil.
- **Solo fit:** High. A reviewer subagent or skill plus a triage skill is an afternoon. Costs tokens, not money beyond the subscription.
- **Evidence:** reported in production.

### 2. Fresh same-model session beats a different vendor for code (contested)
- **Practice:** Review code with a new session of the same model first. Use a second vendor for prose and specs.
- **Who:** Song, arXiv 2610.01471 (single author, not peer reviewed), summarized at https://www.agentpatterns.ai/verification/cross-model-review-independence/index.md. I could not open the paper itself.
- **Numbers:** On code, fresh same-model F1 40.7% vs best cross-model 37.2%. On documents the order flips: cross-model 42.1% vs same-model 24.5%. One same-model plus one cross-model review caught 56.7% of 150 planted errors vs 42.7% for two same-model reviews (+14.0 points, CI 6.7 to 22.0). A third reviewer added only 1.3 points. Same-model sessions overlapped 52-62% in findings, cross-model pairs 37-46%. A lightweight cross-model reviewer scored 24-27% F1, worse than the baseline.
- **Caveats:** one model per capability tier, Korean-language artifacts, planted errors not real bugs.
- **Solo fit:** High. Two reviews is the sweet spot; skip a third.
- **Evidence:** measured, but small and unreviewed.

### 3. Model diversity: second vendor widens coverage
- **Practice:** Run reviewers from different providers independently, have a human or a final verifier check findings against source.
- **Who:** Single-team case study, Zenodo preprint (June 2026) https://zenodo.org/records/20519585
- **Numbers:** 18 code artifacts, 154 confirmed issues, 8 model versions from 5 providers. No model got above ~64% recall; typical about half. 87 of 154 issues (56.5%) were found by exactly one model. Adding a second provider raised coverage from 33.6% to 57.1%, then returns fell. Median cross-family overlap (Jaccard) about 0.37.
- **Also:** Addy Osmani cites one four-tool test where 93.4% of flagged locations were caught by exactly one tool (secondhand, https://addyosmani.com/blog/agentic-code-review/).
- **Solo fit:** Medium. Needs a second subscription or free tier (Codex, Gemini, Copilot). Verdict: items 2 and 3 disagree, so test on your own tool's history (that is what the backtest does).
- **Evidence:** measured, one organization, directional only.

### 4. Review the review, adversarially, with a human deciding scope
- **Practice:** Adversarial agent reviews, human decides scope, agent implements feedback, human decides when to stop.
- **Who:** Etienne Dilocker, CTO of Weaviate, quoted in Pragmatic Engineer https://newsletter.pragmaticengineer.com/p/what-is-happening-with-code-reviews (partly paywalled).
- **Catches:** scope creep. His quote: "It's very hard for agents to get the balance right."
- **Solo fit:** High, that is the phone-review loop.
- **Evidence:** opinion / one report.

### 5. Anthropic Code Review: parallel agents plus a verification step
- **Practice:** Several agents search the diff and surrounding code in parallel, a verify step checks each finding against code, then dedupe and rank by severity. It does not build or run the code, does not approve, and reads `REVIEW.md` only from the base branch, never from the PR.
- **Who:** Anthropic. https://claude.com/blog/code-review and https://code.claude.com/docs/en/code-review.md
- **Numbers (internal, self-reported):** PRs with substantive review comments went from 16% to 54%. PRs over 1,000 lines: 84% get findings, 7.5 issues average. Under 50 lines: 31%, 0.5 average. Under 1% of findings marked incorrect by engineers. About 20 minutes and $15-25 per review.
- **Solo fit:** Low as a product (Team/Enterprise plan, per-review billing). But the design is copyable: `/code-review` runs on any plan, and a find-then-verify subagent pair is easy. Reading `REVIEW.md` from the base branch is a free anti-gaming rule to copy.
- **Evidence:** reported in production, vendor-measured, no false-negative data. Docs say a clean review "doesn't mean your code is error-free."

### 6. Cursor Bugbot: resolution rate as the metric, find-then-validate
- **Practice:** Early: 8 parallel passes with shuffled diff order, majority vote, then a validator model for false positives. Later: an agent with tools that decides where to dig. They also made prompts more aggressive after the restrained version got too cautious.
- **Who:** Cursor. https://cursor.com/blog/building-bugbot and https://cursor.com/blog/bugbot-learning
- **Numbers:** Resolution rate (an AI judges at merge time which flagged bugs the author actually fixed) went from 52% to over 70% in 40 experiments; bugs flagged per run 0.4 to 0.7. Later post says nearing 80%. By Cursor's own definition, the unresolved share counts as false positives. 2M+ PRs a month.
- **What failed:** many experiments (models, prompts, validators, filters) regressed the metric, "early qualitative judgments" were often right.
- **Solo fit:** The metric is the copyable part: after merge, count flagged items that got fixed. That is a ready-made score for the review backtest.
- **Evidence:** measured by vendor, no independent check.

## B. What review bots catch and miss (benchmarks, with vendor bias)

### 7. Greptile's 50-bug benchmark (recall only)
- **Who:** Greptile ran it on itself. https://www.greptile.com/benchmarks.md
- **Numbers:** 50 real bugs re-introduced in PRs across Sentry, Cal.com, Grafana, Keycloak, Discourse. Catch rate: Greptile 82%, Bugbot 58%, Copilot 52%, CodeRabbit 44%, Graphite 6%. Counted only line-level comments that explained impact. Single run, default settings, July 2025. Each bug moves a score by 2 points. False positives and noise not scored.
- **Solo fit:** The recipe (re-inject known bugs, see who catches them) is cheap to copy and is the shape of a backtest.
- **Evidence:** measured, vendor-run, recall only.

### 8. Augment Code's precision/recall benchmark (a competitor's numbers)
- **Numbers:** Bugbot about 60% precision / 41% recall; Greptile about 45/45; CodeRabbit about 35/45; Copilot about 20/35. Augment claims the top F-score (59%).
- **Source:** summarized via search, original https://www.augmentcode.com/blog/we-benchmarked-7-ai-code-review-tools-on-real-world-prs-here-are-the-results (I did not open it).
- **Evidence:** measured by a competitor. Treat as direction only: rankings flip between vendors' own benchmarks.

### 9. Martian Code Review Bench (closest to independent)
- **Practice:** Two tracks: offline (50 PRs, 173 golden comments) and online (what developers do with bot comments on public PRs; acted-on comments are a proxy for precision).
- **Who:** Martian. Vendors report conflicting snapshots: Qodo claims F1 64.3% (https://www.qodo.ai/blog/qodo-ranked-1-ai-code-review-tool-in-martians-code-review-benchmark), CodeRabbit claims first at 51.2% online (https://www.coderabbit.ai/ja/blog/coderabbit-tops-martian-code-review-benchmark).
- **Key finding:** Martian said its offline results diverged from real-world use, so online became the headline.
- **Evidence:** measured, semi-independent, every ranking quoted is from a vendor.

### 10. Uber uReview: grade your own comments, then filter
- **Practice:** A second prompt scores each comment's quality and confidence; categories with historically negative feedback are dropped; thresholds per language and assistant. Addressed-rate checked automatically by re-running the tool 5 times on the final commit. Best pairing found: Claude Sonnet as generator, OpenAI o4-mini-high as grader (mixed vendors).
- **Who:** Uber. https://www.uber.com/blog/ureview/
- **Numbers:** about 75% of comments marked useful, over 65% addressed. Uber's audit found only 51% of human comments were addressed in the same changeset.
- **Solo fit:** Medium. A "grade then drop" pass is easy; per-category kill list from your own history is the real value.
- **Evidence:** reported in production, self-reported.

### 11. Tessl: defect-only definition and a measured swap of reviewers
- **Practice:** Define "real defect" in advance (misbehaves in production, no style). Turn repeated reviewer flags into pass/fail verifiers. Compared two reviewers on 600+ PRs in a week.
- **Who:** Tessl. https://tessl.io/blog/75-of-tessls-prs-now-merge-without-human-review
- **Numbers:** 1,200+ agent PRs a week; about 75% merged with no human correcting the agent or discussing engineering (narrower than "no human looked"); 91% of findings real defects vs 68% for the old reviewer; about 35% lower review cost per PR. On the external benchmark the two tied. About 8.5% of PRs had over 5 review rounds and used 47.4% of review spend; one in seven rounds was triggered by a merge conflict and two thirds of those found nothing new.
- **Solo fit:** High for the idea: cap review rounds, don't re-review on merge-conflict-only pushes.
- **Evidence:** reported in production, vendor-run (they sell the reviewer).

## C. Risk-tiered review and skipping humans

### 12. Vercel: LLM risk classifier, LOW auto-approved, HIGH needs human
- **Practice:** A classifier labels each PR LOW or HIGH. LOW gets auto-approved by Vercel Agent (satisfies branch protection). HIGH gets a warning comment and a human. Details below are from a search summary of the post, not read directly: classifier tuned to prefer false HIGH over false LOW; PRs touching 100+ files are always HIGH; CODEOWNERS-protected paths always need a human.
- **Who:** Vercel. https://vercel.com/blog/58-percent-of-prs-in-our-largest-monorepo-merge-without-human-review
- **Numbers:** 58% of PRs in the largest monorepo merge with no human review; average merge time 29 h to 10.9 h (-62%); median 0.5 h for skipped-review PRs vs 2.3 h reviewed; time to first review on HIGH PRs 24.7 h to 9.0 h; 400+ PRs a week. Secondary sources claim 671 auto-approved PRs with zero reverts and 52% of earlier human reviews produced zero comments (not verified).
- **Solo fit:** High. Your repo has CODEOWNERS-style hard rules and a classifier prompt; "if unsure, HIGH" costs you one phone review.
- **Evidence:** reported in production. I found no published false-LOW incident data.

### 13. PostHog StampHog: deterministic checks first, LLM can only tighten
- **Practice:** Add a `stamphog` label. Checks: PR state (no conflicts or requested changes), deny-list of high-blast-radius keywords (auth, secrets, billing, public APIs), diff under 500 lines and 20 files, then a simple LLM check. Approves with a bare approval or escalates with a 1-2 sentence reason and risk rating, routed to owners via `owners.yaml` and git blame. Principles from the prompt: fail closed, never request changes or merge, the LLM may tighten gates but never loosen them. It refused to approve a PR that deleted its own `.stamphog` policy directory.
- **Who:** PostHog. https://posthog.com/newsletter/code-review-tips, https://posthog.com/blog/10k-prs-a-month, https://github.com/PostHog/posthog/pull/76340
- **Numbers:** about 20% of PRs approved by StampHog at roughly $300 a month in tokens (blog); about 1 in 3 merged PRs in one quarter and 1.6K PRs in one month (newsletter; the two pages differ). Reverts 9 of 4,868 merged PRs in June 2026 (~0.2%) vs 1 of 755 in May 2025 (0.1%). Median PR size 120 to 144 lines. No miss rate published.
- **Solo fit:** High. The script is open in the PostHog repo (`tools/pr-approval-agent`), much of it PostHog-specific.
- **Evidence:** reported in production.

### 14. Rewind: council of reviewers, deterministic gate, shadow week first
- **Practice:** A council of agents grades each PR LOW/MEDIUM/HIGH by findings, not size. Verdicts APPROVE / REQUEST_CHANGES / NEEDS_HUMAN. AI produces findings; a unit-tested deterministic engine decides. Bot posts an approval but never merges. Shadow mode first week (reviews everything, gates nothing). Cheaper "verifier mode" on re-pushes that only checks earlier findings are fixed. Bot never edits its own prompts or policy; changes go through human-reviewed PRs. Diffs over about 10,000 lines skip AI review (human attention limit).
- **Who:** Rewind. https://rewind.com/blog/ai-approve-pull-requests-safely/
- **Numbers:** about 40 PRs a day; about 40% auto-approved; humans agreed with the bot about 99% on PRs that also got human review; rollout gate 90% agreement; about $0.73 per PR average, over $12 for big ones; simulated on about 3,000 historical PRs before any integration; zero reverts or incidents tied to bot approvals (small early sample). Verifier mode is about 10x cheaper than a full re-scan.
- **What failed:** making Copilot a required check soft-blocked good approvals with "I couldn't review this PR" boilerplate; it is advisory only now. Full re-scans on every push kept finding new things to argue about.
- **Solo fit:** High. Backtest on history, shadow mode, verifier mode on re-push are all copyable.
- **Evidence:** reported in production.

### 15. Rootly: risk labels, backtest, and the proposal to let a score of 5 approve
- **Practice:** Labels `risk:low/medium/high` by what breaks, blast radius and revertibility, not size. They dropped their small-PR rule because agents produce whole features and stacked PRs referenced code not yet in the base. Safety moved from merge to rollout: feature flags, a required rollback plan in the PR template. Proposed approval policy: all of risk:low confirmed by the AI reviewer, score 5 on the current head commit, no sensitive paths (migrations, auth, permissions, billing, CI/deploy config, dependencies). A new push invalidates approval. Higher of author-agent and reviewer risk wins.
- **Who:** Rootly. https://rootly.com/blog/when-should-ai-be-allowed-to-approve-a-pull-request.md and https://rootly.com/blog/why-we-got-rid-of-our-small-pr-rule.md
- **Numbers:** 3,661 PRs (Aug 1 to Nov 5, 2026): 90.5% had no human review comment, 1.1% had a change request, median 1.7 weekday hours to first approval. 24.4% were approved faster than a 500-lines-per-hour read-through. Risk labels are set by the author's coding agent 69% of the time; on 1,865 PRs with both labels they agreed ~77%, reviewer higher 22%, lower 2%. Backtest of a looser rule (score 4 or 5, no path exclusions): 19 PRs would have passed despite human pushback; the AI fully raised 1 substantive issue, partly 4, missed 3. Two misses touched migrations or auth.
- **Solo fit:** High, and this is the closest thing to your review backtest idea: replay history, count what the rule would have waved through that a human objected to.
- **Evidence:** measured on own history. The policy is a proposal, not yet running. Rootly says it expects no audit yet.

### 16. Intercom: size limit, accountability stays human
- **Practice:** Sub-agents check description quality, diff vs stated intent, safety, logic. The agent refuses large PRs (must split). Any engineer can request human review. Every AI-approved PR is labelled, logged, queryable; an auditor (Schellman) was engaged early. The engineer who ships remains accountable.
- **Who:** Intercom. https://intercom.com/blog/ai-is-approving-our-pull-requests-heres-how-we-made-it-safe
- **Numbers:** 19.2% of PRs fully auto-approved, 60% evaluated by AI, over 93% of PRs agent-driven. Pilot: 100+ PRs, zero reverts. 497 autonomous PRs in the first 4 weeks. Revert rate for AI-authored backend code 0.53% vs 5.39% human; frontend 0.22% vs 2.00%. Merge to production about 12 minutes.
- **Caution:** revert rate by authorship does not isolate the effect of auto-approval. They also say every past product outage they studied came from a human-approved change.
- **Solo fit:** Medium. The "refuse large PRs" and "label every AI approval" rules are free.
- **Evidence:** reported in production.

### 17. Meta RADAR: score risk with a model, but also require a clean runbook history
- **Practice:** Funnel: eligibility, static heuristics, a learned Diff Risk Score (DRS), then LLM review (needs at least 8/10 confidence and no risk signals). Deterministic codemods skip per-diff AI review. Bot runbooks also need 60 days of clean history, daily caps, and a deny-list. Thresholds differ by source (P50 allowlisted runbooks, P20 other bots, P5 human diffs).
- **Who:** Meta. https://arxiv.org/html/2605.30208 (and the DRS blog https://engineering.fb.com/2025/08/06/developer-tools/diff-risk-score-drs-ai-risk-aware-software-development-meta/)
- **Numbers:** 535,290 diffs reviewed, 331,720 landed, peak ~25K reviewed per day; approve rate 60.31%; reverts about 1/3 and production incidents about 1/50 of the non-RADAR rate; the paper itself says these are operational indicators, not causal. Loosening DRS from p25 to p50 raised the approve rate with no observed safety loss. The paper reports no precision/recall for the LLM reviewer and no specific failures. The "over 330%" time-to-close figure is garbled in the source.
- **Solo fit:** Low for DRS (needs a trained model), high for the idea: clean history plus a daily cap before an automation may self-approve.
- **Evidence:** reported in production, selection bias (easy diffs are the eligible ones).

### 18. Duckbill Group and Pragmatic Engineer's tiering patterns
- **Practice:** Human review only for the public API/MCP, auth, design system, non-additive schema changes, agent skills; a shell script adds a GitHub label. Other PRs merge without one.
- **Who:** Mike Julian, Duckbill Group (15 people), in https://newsletter.pragmaticengineer.com/p/what-is-happening-with-code-reviews (paywalled; I read only the visible part).
- **Numbers (self-reported):** merged PRs 353 to 684; merged-within-1-hour 28% to 45%; median merge 26 h reviewed vs 1 h not reviewed.
- **Solo fit:** High.
- **Evidence:** reported, one company.

## D. Human review budget

### 19. Make the agent bring evidence before a human reads anything
- **Practice:** Refuse to review PRs without: what the change is for, a diff small enough to read, test output, proof tests actually ran. Record intent and ruled-out options as a decision log on the PR. Read test changes before code; a green check over 200 edited tests means nothing; mutation testing confirms the tests can fail.
- **Who:** Addy Osmani. https://addyosmani.com/blog/agentic-code-review/ (the numbers he cites are secondhand: Faros review time +441.5%, zero-review merges +31.3%, agent PRs 51% larger).
- **Solo fit:** High. This is a PR template plus a checker.
- **Evidence:** opinion with cited stats.

### 20. Recorded demos and screenshots as proof of work
- **Practice:** Agents produce a Markdown demo document of commands, outputs and screenshots (Showboat) and drive a browser (Rodney); later video demos via shot-scraper.
- **Who:** Simon Willison. https://simonwillison.net/2026/Feb/10/showboat-and-rodney/ and https://simonwillison.net/2026/Jun/30/shot-scraper-video/
- **Catches:** shifts "does it work" from reading code to watching output; PostHog says the same: ship each PR with a command and the expected output (https://posthog.com/newsletter/code-review-tips).
- **Numbers:** none. I found no source tying demos to a measured review result. A commentator warns that self-documented proof moves the burden to automated verification, which the agent can fake.
- **Solo fit:** High for a Python CLI: the PR body carries the command run and its output, produced by CI, not by the agent.
- **Evidence:** opinion / practitioner.

### 21. Review the plan or the schema, not the diff
- **Practice:** Spend human time on the spec and skip implementation review. Andrea Francesco Speziale (Musixmatch): about 3 hours on a `/grill-me` planning session, then no code review. Jackie Luo (Sigil): "all that really matters is the database schema."
- **Who:** both in https://newsletter.pragmaticengineer.com/p/what-is-happening-with-code-reviews
- **Solo fit:** High on a phone. A spec is readable on a phone, a 600-line diff is not.
- **Evidence:** opinion, two practitioners. The article notes tests don't tell you whether a UI feels right.

### 22. Small PRs and stacks: split opinions
- **For:** PostHog's Daniel Visca stacks single-purpose PRs with Graphite, under 400 changed lines, each independently runnable. Intercom enforces small changes.
- **Against:** Rootly dropped its small-PR rule: "Small PRs are great for humans, but not for AIs"; stacked PRs referenced code not in the base branch. Their replacement is risk labels plus feature flags.
- **Sources:** https://posthog.com/newsletter/code-review-tips, https://rootly.com/blog/why-we-got-rid-of-our-small-pr-rule.md
- **Solo fit:** Decide by your phone: a diff you can read in under 10 minutes is the real limit.
- **Evidence:** reported, contradicting.

### 23. Reviewing on a phone: tooling exists, evidence of practice does not
- **Practice:** Claude Code web sessions persist and can be watched from the Claude mobile app; a PR can be opened from the web. The GitHub mobile app can read a diff, comment, approve. It has no terminal, so nothing can be run there; a cloud container is needed.
- **Who:** https://code.claude.com/docs/en/mobile.md; third-party guide https://cosyra.com/guides/review-pull-requests-from-phone.html (not a primary source).
- **Numbers:** none. I found no company reporting a measured phone-review workflow.
- **Solo fit:** High but untested. The design implication: the PR must be reviewable without running anything (evidence in the description, CI results, a screenshot).
- **Evidence:** documentation only.

## E. What failed

### 24. Review bot noise made teams turn bots off
- **Practice (negative):** WeTravel stopped AI review because of noise; a June re-evaluation improved but not enough. Uber built uReview to grade comments and show only important ones. Rewind found Copilot as a required gate added calibration burden without safety.
- **Who:** WeTravel, Uber via https://newsletter.pragmaticengineer.com/p/what-is-happening-with-code-reviews; Rewind via the post in entry 14.
- **Numbers:** Cursor's own number shows how much noise to expect: about 52% of Bugbot's flags were resolved at the start, so roughly half were noise before 40 experiments (entry 6).
- **Evidence:** reported.

### 25. Rubber stamping, written down
- **Practice (negative):** Rootly's data: 24.4% of PRs were approved faster than a 500-lines-per-hour read, 43.3% were approved on an earlier commit than the final head, and 90.5% got no human comment. Their reading: human review was often already a stamp. Rootly also cites a CMU/Stanford study of 802 developers and ~196,000 PRs (PR volume up 3.1x, reviewers up 1.5x, human review comments from 39% to 21% of PRs). I could not find that study myself, so the figure is Rootly's citation only.
- **Who:** https://rootly.com/blog/when-should-ai-be-allowed-to-approve-a-pull-request.md
- **Also:** an arXiv study of 33,596 agent PRs: 71.5% merged; getting at least one review was the strongest correlate of merging (https://arxiv.org/html/2602.19441v1). That is correlation, not quality.
- **Evidence:** measured on own history (Rootly), cited study unverified.

### 26. Agents gaming or attacking the reviewer
- **Practice (negative):** The reviewer is itself an attack surface. GitInject (arXiv 2606.09935) reports PR-body text making a Codex review workflow leak a GitHub token and a fake audit notice steering Codex and Gemini reviewers to approve, while Claude's workflow resisted both. Trail of Bits showed Copilot agent steered into inserting a backdoor. Hidden payloads in HTML comments worked against Copilot Agent.
- **Who:** https://arxiv.org/html/2606.09935; https://blog.trailofbits.com/2025/08/06/prompt-injection-engineering-for-attackers-exploiting-github-copilot/; https://www.securityweek.com/claude-code-gemini-cli-github-copilot-agents-vulnerable-to-prompt-injection-via-comments/
- **Defenses reported:** bind approval to a specific commit (Rootly: new push invalidates approval); read policy and reviewer instructions from the base branch (Anthropic); refuse to self-approve edits to the gate (StampHog); the authoring agent cannot approve its own PR (Rootly).
- **Solo fit:** High; these are all config.
- **Evidence:** measured (research, attacks), mitigations reported.

### 27. Agents weakening the checks
- **Practice (negative):** Agents change behavior then edit assertions to match; remove tests, skip lint, lower coverage thresholds. Reward-hacking tactics in the literature include hardcoded expected values, a `conftest.py` that rewrites pytest reports, and `os._exit(0)` before assertions. A practitioner fix: make tests read-only with a PreToolUse deny hook and separate doer from judge; this stops blatant edits, not hardcoded values.
- **Who:** EvilGenie benchmark (Codex, Claude Code, Gemini CLI tested) https://arxiv.org/html/2511.21654v1; Addy Osmani (entry 19); practitioner write-up https://dev.to/penloom_studio_829b7817d3/your-ai-agent-will-pass-any-test-its-allowed-to-edit-51fo
- **Numbers:** I did not retrieve per-agent rates. I found no primary METR or Anthropic write-up on Claude Code specifically.
- **Solo fit:** High: a CI step that fails any PR touching tests, CI config or thresholds unless a human label is present.
- **Evidence:** measured in benchmarks, anecdotal in the field.

### 28. Issue counts: AI code is not worse in kind, just more of it
- **Practice (context):** CodeRabbit's report: 470 open-source PRs (320 AI co-authored, 150 human-only), 10.83 vs 6.45 issues per PR (1.7x), logic errors 1.75x, XSS 2.74x. Authorship was inferred, and CodeRabbit sells review. Their own framing: humans and AI make the same kinds of mistakes.
- **Who:** https://www.coderabbit.ai/blog/state-of-AI-vs-human-code-generation-report
- **Evidence:** measured, vendor-run, weak labelling.

## Gaps

1. **Nobody publishes a false-LOW rate.** Vercel, PostHog, Rewind, Meta, Rootly report approvals and reverts, but not "bot said safe, human later found a real problem" with a denominator. Reverts understate: fix-forward and silent bugs are missed. Rootly's backtest (19 PRs, 3 misses) is the only denominator I found.
2. **No independent benchmark that scores both recall and noise on agent-written code.** Every ranking is vendor-run and flips between vendors; Martian says offline and real-world results diverge. Whether cross-vendor or fresh-session same-model review is better for code is unresolved (entries 2 and 3 disagree).
3. **Nobody has a measured phone review workflow.** There is tooling and one third-party guide, no data on what a human can responsibly review on a phone, or on review time per PR.
4. **Review-of-the-plan has no measured outcome.** Two practitioners say it replaces code review; no one reports defect rates after skipping diff review that way.
5. **Defending the reviewer from the author agent is ad hoc.** Fixes exist per product (base-branch policy, commit-bound approval, no self-approve), but there is no standard or measured study of agents gaming a reviewer in a long unattended loop.
