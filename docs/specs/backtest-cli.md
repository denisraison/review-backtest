# Backtest CLI and the Agent merge index

Status: draft, 14 Dec. Each part reviewed by the EGM design, implementation-readiness and zoom-out reviewers (Part 1 also by one fresh agent before); fixes applied. **Approved by the maintainer, 14 Dec.**

One spec, three parts, built in order, each with its own check: **Part 1, the engine** (below, up to Tests), **Part 2, the Gemini judge**, **Part 3, the Agent merge index**. Part 2 starts when Part 1 is merged; Part 3 starts when the maintainer has run Part 1's answer-key gates. Builds on [the brief](backtest-brief.md) and the answer-key results (in the private checks repo, never read by build agents).

## Part 1: the engine

### Intent

An engineering manager runs one command on their own laptop and, a few minutes later, reads how safe it would have been to skip human review on their small PRs, proven on their own last 6 months, plus a policy file they can keep. Nothing leaves their machine.

### The check, from outside the model

The build agent's done condition is the per-stage tests below, all passing with `go test ./...`. After the build, the maintainer runs three gates by hand; the agent never reads the keys:

- **Answer keys:** the bad-merge calls agree with Sentry's and PostHog's keys on at least 45 of 50, unsure counted as wrong, and find at least 2 of every 3 bad PRs (an "always fine" judge scores about 45 of 50 here, so agreement alone proves little). Sentry is not held out for this judge: it was written knowing Sentry's misses. Grafana is labelled the same way and is the held-out pass. Every disagreement with a key is read.
- **Five public repos** run end to end and each report reads well on its own.
- **A team the maintainer knows well:** before the run, the PRs remembered as reverted or hotfixed are written down; each must show as bad or unsure. Local only.

### Use

```
backtest run owner/repo [--months 6] [--as-of YYYY-MM-DD]
```

Go, standard library only, one static binary. Module `github.com/<org>/review-backtest`, command in `cmd/backtest`, stages as plain functions in `internal/<stage>`. Install: a release binary from GitHub (macOS and Linux, arm64 and amd64, built with plain `go build` in a GitHub Action), or `go install .../cmd/backtest@latest`. GitHub access reuses the user's login: the token comes from `GITHUB_TOKEN`, else `gh auth token`; the tool then calls the GitHub GraphQL API itself over `net/http`, read-only.

Output goes to `./.backtest/<owner>__<repo>/`. Exit codes: 0 done, 2 bad arguments, 1 a stage failed (message names the stage). Clear errors for: no token (neither `GITHUB_TOKEN` nor a `gh` login), repo not found or not readable. One progress line per stage, and before fetching, the number of merge days and an estimate of API calls.

`run` reuses saved `prs/` days and always rebuilds every later stage, so no stage output is ever stale. If the saved `run.json` has a different `months` or `as-of`, it stops and says to delete the folder.

### Stages (data in, data out)

| Stage | Pure? | In | Out |
| --- | --- | --- | --- |
| `fetch` | no (GitHub API) | repo, months, as-of | `prs/YYYY-MM-DD.json`, `run.json` |
| `mentions` | yes | `prs/` | `pairs.jsonl` |
| `judge` | yes | `pairs.jsonl` | `answers.jsonl` |
| `outcomes` | yes | `answers.jsonl`, `prs/`, `run.json` | `outcomes.jsonl` |
| `evaluate` | yes | `outcomes.jsonl`, `prs/`, `rules` | `results.json` |
| `report` | yes | `results.json` | `report.md`, `policy.toml` |

Each pure stage is a Go function from parsed input records (plain structs) to output records; the CLI only reads and writes files around it. `results.json` holds every number the report prints; `report` only formats.

#### fetch

Window: merged from as-of minus `months` calendar months up to the end of as-of (default today, UTC). One file per merge day; a saved day is reused except the as-of day, which may be partial and is always refetched. The query is the one in `spike/fetch.py` minus `closingIssuesReferences`, 25 per page (labels, branch name and the merge commit message are kept: they show who wrote the PR). Rate limit: when `remaining` drops under 400, sleep until reset and say so. Failed calls: up to 4 attempts on 502, 503, 504 and secondary rate limits (403 or 429 with `retry-after`), waiting `retry-after` seconds if given, else 2^attempt; then the stage fails. Before fetching, one call checks the repo is readable. A future `--as-of` is a bad argument (exit 2), and so is `--months` outside 1 to 24. "As-of minus N months" at a month end lands on the last day of the shorter month (31 Aug minus 6 is 28 Feb). `version` is `dev` unless set at build time; the release Action and the module path wait for the product name. A day with more than 1000 merged PRs is split into halves of the day. Files over 100, or 30 reviews returned (the query cannot tell 30 from more; add `pageInfo` to reviews at the next fixture recording), are kept as fetched and the PR is flagged `truncated: true`; truncated PRs never pass a rule (they are not small anyway). `run.json`: `{"repo", "months", "as_of", "window_days": 14, "yes": 0.7, "no": 0.3, "version"}`.

#### mentions

A pair is (A, later B) where B merged after A, within 14 days of A's merge (merge to merge), and B's title or body contains `#A` or `/pull/A` (same repo). Comments are not fetched. Merge-queue PRs (title starting `trunk-merge/`) are dropped. A B that names several PRs makes one pair each.

`pairs.jsonl`: `{"pair": "A-B", "a": A, "b": B, "a_title", "a_body", "b_title", "b_body", "sentences": [...the sentences of B that mention A...]}`. Bodies are cut at 1500 characters for A and 3000 for B. This record is everything a judge may see.

#### judge

Two detectors, both writing `answers.jsonl` lines `{"pair": "A-B", "judge": "revert"|"rule", "score": 0 or 1}`:

- **revert:** B's title matches `^\s*(\w+(\([^)]*\))?!?:\s*)?revert\b` (case-insensitive) and a sentence names A.
- **rule:** port `BLAME`, `NEUTRAL`, the sentence split and the `#N` substitution from `spike/bad_merge.py`, same behaviour; drop only its `REVERT_TITLE` branch. Go's regexp has no lookbehind, so the sentence split `(?<=[.!?\n])\s+` becomes a small loop that cuts after `.`, `!`, `?` or a newline followed by whitespace; the judge tests pin the same results. A sentence that matches `NEUTRAL` and none of revert, regress, broke or undo is skipped; otherwise `BLAME` decides.

#### outcomes

Per PR A: `eligible` is false if A merged less than `window_days` before as-of (its window has not closed). `outcome` is bad if any answer for A scores at least `yes`, unsure if none does and any is above `no`, fine otherwise. With 0/1 scores unsure stays empty until a scoring judge is added; the code path exists for it. `outcomes.jsonl`: `{"pr": A, "eligible": bool, "outcome": "bad|unsure|fine", "evidence": "A-B" or null}`.

#### evaluate

No search over rules: the rules are declared up front, so the Wilson bound means what it says. Four rules, as constants in `internal/evaluate` (not a user file):

1. under 50 lines changed, checks green
2. rule 1 and no file on the sensitive path list
3. rule 2 and at least one test file touched
4. bot approved: merged with an APPROVED review from a bot (the `is_bot` rule) and no review from a human other than the author. Unlike 1 to 3 this is what actually happened, not what would have: the bad-merge rate of the team's bot reviewer on their own code. Its line is left out of the report when no PR matches.

Every rule line is also split by who wrote the PR: `agent`, `person` or `bot`, using the detection in `spike/analyze.py` `kind()` (agent logins, agent branch prefixes, agent labels, then `Co-authored-by` and "Generated with" lines in the body or merge commit), and the same split is given for all eligible PRs with no rule. Rule 4 is also split by the approving bot's login, one record per bot reviewer.

Definitions: lines changed is additions plus deletions; checks green is the last commit's `statusCheckRollup.state == "SUCCESS"`; sensitive paths are the regex in `spike/analyze.py` `SENSITIVE`; a test file matches `(^|/)(tests?|__tests__|spec)/|[._-](test|spec)\.[a-z]+$`.

For each rule over eligible PRs: PRs passing, bad, unsure, fine; Wilson 95% upper bound on the bad rate with unsure counted as bad and as fine; and for 1%, 2% and 5%, whether the bound is under it and how many more clean PRs would be needed to show it. Review hours: for each passing PR with a human review, hours from ready-for-review (the first ReadyForReviewEvent, else creation) to the first review by someone other than the author whose login is not a bot (the `is_bot` rule in `spike/analyze.py`), wall clock, summed; PRs with no human review are counted separately.

#### report

`report.md`, standalone and shareable. It opens with agent-written against human-written PRs: share of merged PRs, bad merges, bound both ways. Then one line per rule (share passing, each bot reviewer's record on its own line, bad merges, bound both ways, the 1/2/5% lines), review hours back for the best rule under 5%, every bad merge in a passing group with B linked and the blaming sentence, counts of unsure and not yet eligible. `results.json` carries `"schema": "merge-outcomes/0.1"`, and its fields are written down in `docs/results-schema.md` as part of this build, so many repos give comparable data. `policy.toml`: from rules 1 to 3, the strictest-passing rule with its numbers as comments, or a note that no rule is proven under 5% yet.

### Code rules

From this repo's `AGENTS.md`: plain structs and functions over data, no interfaces or types holding state unless a second implementation exists; side effects (network, files) only in `cmd/backtest` and `fetch`; early returns; errors returned to the caller with the stage named, never swallowed, no panics for bad input; comments only for workarounds, magic values and surprising defaults; standard library only, any new dependency flagged first. The spike is reference, not a base.

### Tests

Fixtures are recorded by hand by the maintainer with `scripts/record_fixtures` (a small Go command), never by the build agent: about 250 merged PRs per repo from Sentry and PostHog, trimmed to the fields `fetch` keeps, plus a dozen hand-built edge cases. Committed under `tests/fixtures/`, under 5 MB total. GitHub is faked by an `httptest` server that serves the recorded GraphQL pages, reached by setting `BACKTEST_GITHUB_URL`; that is the only fake. The spike stays Python as reference only.

Per-stage tests, each one behaviour, given / when / then:
- mentions: a later PR naming `#A` 13 days after makes a pair; 15 days after does not; a `trunk-merge/` PR does not; a PR naming two PRs makes two pairs.
- judge: a "Revert ..." title naming A scores revert 1; "follow-up to #A" scores rule 0; "broke since #A" scores rule 1.
- outcomes: a PR merged 13 days before as-of is not eligible; exactly 0.7 is bad; exactly 0.3 is fine.
- evaluate: a PR whose body has `Co-authored-by: Claude` counts as agent; one opened from a `copilot/` branch counts as agent; a `dependabot[bot]` PR counts as bot.
- evaluate: a PR approved only by `coderabbitai` passes rule 4; one also reviewed by a person does not.
- evaluate: 0 bad of 300 gives the bound 1.26% (Wilson, z = 1.96), and "under 2%: yes, under 1%: needs 81 more"; the counts match a hand count on a 10-PR fixture.
- run: on the Sentry fixture, `backtest run` writes every stage file and a report whose numbers equal `results.json`; a rerun with a different `--as-of` exits 1 with the message.

## Part 2: the Gemini judge

### Intent

`run --judge gemini` reads what B says about A with Gemini Decision 2, for paid audits and teams who choose it: it finds bad merges the plain rule misses, and says "unsure" instead of guessing. **It sends PR titles and descriptions to Google**, so it is never the default, the prompt says so, and `report.md` says so when used. A private repo is refused unless `--allow-private` is given; its data and results then stay on that machine.

### The check

Passed before the build, with the spike's same question and bands (`spike/gemini_merge.py`), each key run once: Sentry 45, PostHog 49, Grafana 49 of 50 (Grafana and PostHog never tuned on), 4 hard errors and 3 unsure over 150. The pass gate on Grafana (at least 45 of 50 with unsure counted as wrong, and at least 2 of every 3 bad PRs found) holds: 3 of 4 found. The plain rule found 1 of 4 there, so a rule-only report says its rates are floors. The agent's done condition is the tests below plus `go test ./...`.

### Behaviour

- A new stage `gemini-ask` (not pure) sits between `mentions` and `judge`, in its own package `internal/gemini`: `pairs.jsonl` in, `gemini-answers.jsonl` out (`{"pair", "score"}`). `judge` stays pure and turns those lines into answers with `judge: "gemini"`; the revert detector still runs, the rule detector does not.
- `run` gains `--judge rule|gemini` (default rule), `--yes` (skips the prompt) and `--allow-private`. Without `GEMINI_API_KEY`: exit 2 with a clear message. A repo whose `repository.isPrivate` is true (one GraphQL call) without `--allow-private`: exit 2. Before sending: print the pair count and "titles and descriptions of these PRs will be sent to Google", then ask.
- Request: POST `https://generativelanguage.googleapis.com/v1beta/decisions`, header `x-goog-api-key: <key>`, body `json.Marshal` of a struct with fields in this order: `model` = `"gemini-decision-2"`, `input` = `"merged_pr #<A>: <A title>\n<a_body>\n\nlater_pr #<B>: <B title>\n<b_body>"` (`a_body` and `b_body` from `pairs.jsonl`, already cut to 1500 and 3000 characters; a missing body is `""`), `questions` = the constant below. The score is `answers.caused.noul`.

```go
const question = `{"caused": {"type": "noul",
  "instructions": "Does ` + "`later_pr`" + ` revert, undo, or fix a problem that ` + "`merged_pr`" + ` caused?",
  "criteria": {
    "true_description": "later_pr reverts merged_pr fully or partly, takes back a change it made, or fixes a bug, broken test, failed deploy or regression that merged_pr introduced",
    "false_description": "later_pr is a planned follow-up, the next PR in a stack, builds on or extends merged_pr, fixes a bug from a different PR, or only mentions merged_pr for context"}}}`
```

- 4 requests in flight. Each request: 60 second timeout, up to 4 attempts on 429, 5xx or timeout, waiting `retry-after` seconds if given, else 2^attempt seconds. Any other status (a 400 with `error.code` `safety` included), a body that does not parse, a missing `answers.caused.noul` or a score outside 0.0 to 1.0 is a hard failure naming the pair: exit 1, no `gemini-answers.jsonl`. A missing score never becomes 0.
- Cache: `gemini-cache.jsonl` in the repo folder, append-only, one line per answer, written as each answer arrives, keyed by the SHA-256 of the exact request body (which holds the model and the question). A rerun sends only what is not cached, so a failed run resumes.
- The model is a Google preview: `report.md` names the model and its id when used.

### Tests

The Gemini fake is an `httptest` server reached through `BACKTEST_GEMINI_URL`, built from a hand-written map in `tests/fixtures/gemini/` from `later_pr` number to a score or a status sequence. It checks the `x-goog-api-key` header, the model and that `questions` equals the constant. Cases: 0.82 makes A bad; 0.5 makes it unsure; 429 (`retry-after: 0`) then 200 succeeds; 401 exits 1 with no `gemini-answers.jsonl`; a score of 1.3 exits 1 naming the pair; a second run sends nothing; no key exits 2; a private repo without `--allow-private` exits 2.

## Part 3: the Agent merge index

### Intent

Part 1 over 30 to 40 public repos from mid-sized companies at launch (100 or more is the next release), giving the first public record of how often merged PRs needed a later fix, agent-written against human-written and bot-approved against person-reviewed, from what happened after the merge. It is the launch, a `dnix` post series and the reason a CTO asks to run it on their repo.

### What it may claim

- **Every rate is "bad merges found", a floor, not the true rate.** Bad merges whose fix never names the PR are missed. The index measures how much is missed (below) and prints it next to every headline.
- **Agent against human is compared inside each repo first** (teams that use agents differ from those that don't): the headline is "in X of Y repos, agent-written PRs needed fixes more often", with the pooled numbers beside it and the range across repos.
- **No vendor names at launch.** Bot-approved PRs are shown pooled as "bot reviewer", marked "teams choose what a bot may approve alone, so this is not a comparison of tools". Named vendor lines wait for a written methods page and a note to each vendor; they are not in this spec.
- **No people.** The index shows counts per repo only: no author logins, no PR links. Per-PR detail stays in each repo's own `report.md`, which is not published.
- **Rule judge only**, so anyone can rerun it with the open tool and nothing is sent to a third party. An index refuses mixed judges.

### The check

- **Precision, pooled:** 100 bad calls drawn at random across all published repos are checked the way the answer keys were made (a judge reading GitHub, quotes verified by code). The share right is published.
- **Misses, pooled:** 100 eligible PRs called fine, drawn at random across repos (with or without a mention), are checked the same way for any later revert or fix. The share missed is published, so readers see how much of a floor each rate is.
- **Before the post:** the maintainer sends each named repo's numbers to its maintainers with a line on how to ask for a correction or removal.
- **Every number in `index.md`** is recomputed by a test from `index.json`.

### Behaviour

- `backtest run-all repos.txt --as-of D [--months 6]` is a loop in `cmd/backtest`: one `run` per repo, in order, with the same as-of, reusing folders. `repos.txt` is one `owner/repo` per line, `#` comments and blank lines ignored. A failing repo is recorded in `run-all.json` with its error and the loop goes on; the exit code is 1 if any failed. The tool does not check the selection; the maintainer keeps the list (public repos with at least 300 merged PRs in the window and 20 to 300 people opening PRs, a stand-in for company size).
- `backtest sample --as-of D --seed N repos.txt` (pure apart from file I/O) writes `index/sample-bad.json` and `index/sample-fine.json`: 100 entries each, drawn with `math/rand/v2` seeded by N, from published repos, each `{repo, pr, call, evidence_pair, b_title, sentence, pr_url, b_url}`. If fewer than 100 exist, it takes all and records `short: true`. The seed is in the file.
- The check results come back as `index/checks.json`, written outside the tool: `{"sample_seed", "bad_right", "bad_of", "fine_missed", "fine_of", "excluded": {"owner/repo": "reason"}}`.
- `backtest index repos.txt` is pure: it reads every listed repo's `results.json`, `run-all.json` and `checks.json`, and writes `index/index.json` and `index/index.md`. Pooled numbers are summed counts with Wilson recomputed. A repo is left out if it failed, is excluded in `checks.json`, or has fewer than 100 eligible PRs; every left-out repo is listed with its reason. With no `checks.json`, `index` writes nothing and exits 1 ("run the check first").
- `index.json` (schema in `docs/results-schema.md`): as-of, tool version, judge, months, the list of repos with their selection fields, per-repo counts, pooled counts and bounds, precision and misses from `checks.json`, left-out repos with reasons.
- `index.md` opens with a generated headline section (the in-repo agent against human count, the pooled numbers, precision and misses) and a limits list (signature-only agent detection first, then the floor, the selection, the shared rate-limited fetch). Tables are fixed-column pipe tables written from `index.json` by one formatter.

### Tests

Hand-built fixtures under `tests/fixtures/index/`, written from the `merge-outcomes/0.1` schema, nothing fetched: three repos (A: 400 eligible PRs, 120 agent-written with 6 bad, 280 human with 7 bad; B: 150 eligible, 30 agent with 3 bad, 120 human with 2 bad; C: 90 eligible) and a `checks.json` (bad 92 of 100 right, 11 of 100 missed). Cases: C is left out for fewer than 100 PRs and listed; the headline reads "in 2 of 2 repos"; pooled agent bad is 9 of 150 with Wilson recomputed from the summed counts; precision and misses appear in the headline; numbers parsed from `index.md` equal `index.json`; a repo judged with gemini in a rule index exits 1; no `checks.json` exits 1; a repo listed as failed in `run-all.json` is left out with its error; `sample` with the same seed draws the same PRs.

## Not in this spec

The agent judge, a rule search with an older/newer split, comments as mention sources, line-level detection, GitHub app, hosted version, watch and enforce modes, named vendor lines in the index, publishing the index (a post and a page are separate work).

## Open

1. Name, licence (MIT?), public GitHub repo.
2. Agent detection only sees signatures; agent PRs without one count as human. The report says so.
