# Review backtest: brief

Status: brief, 12 Dec 2026. The full spec is written after the spike answers the questions at the bottom.

## The job

From a team's own merged PR history, show which PRs could have skipped human review under a written policy, and prove with a confidence bound that it would have been safe.

Who: a CTO or engineering manager at a 20 to 200 engineer company whose team waits too long for reviews.

## In and out

- **In:** one GitHub repo, the last 6 months of merged PRs. Per PR: size, file paths, author, checks, review events and their times, merge time, title and description. Then the later PRs that mention it (line ranges dropped for the first version: [CLI spec](backtest-cli.md)).
- **Out:** a report and a policy file.
  - Share of PRs the policy marks as safe to skip review.
  - Bad merges among those, and the upper bound on the bad-merge rate at 95% (Wilson).
  - Review hours that would have come back (wait to first review times eligible PRs).
  - The policy itself as a plain file the team can read and change.

## Bad merge (decided 14 Dec)

A merged PR is bad if, within 14 days, a later PR that mentions it reverts it, undoes it, or fixes a problem it caused. Code finds the later PRs that mention it; Gemini Decision 2 (Google, `gemini-decision-2`) answers one yes/no question per pair, and code decides: any pair at 0.7 or more is bad, a top score between 0.3 and 0.7 is unsure and shown as unsure, with the bound reported both ways, otherwise fine. Teams that won't send PR titles and descriptions to a third party get the plain pattern rule instead, reported as a floor. Measured against the three answer keys, each run once: Gemini 45, 49 and 49 of 50 (4 hard errors, 3 unsure); the pattern rule 47, 47 and 45 (11 hard errors), finding 1 of Grafana's 4 bad PRs.

## Policy, first version

Plain rules, no model at run time: lines changed under a limit, no paths on a sensitive list, checks green, tests touched (whether logic changed is a later model check). Code computes every number.

## The check, from outside the model

- **Answer key:** on one public repo, two models label 50 merged PRs separately (bad merge or not), neither seeing the tool's output nor the other's labels: on Sentry a Claude agent reading GitHub and Gemini judging from read-only evidence collected by code; on the held-out PostHog repo two Gemini models from the same evidence (the agent route was dropped: 41 of 50, most of its "fine" answers unchecked). Where they agree, that is the key. Where they disagree, plus 5 random agreements, a third model on a stronger tier reads the later PRs on GitHub and must quote the exact sentence that shows a revert or fix; `label/check_quotes.py` confirms every quote appears verbatim in that PR, and a missing quote fails the label (the maintainer, 14 Dec: without knowing the repo he cannot judge these either; replaces the maintainer labelling 15 blind and the maintainer checking disagreements). If the judge overturns any of the 5 random agreements, agreement alone is not trusted and every PR goes to the judge. Weaker than a human key: the held-out repo is where a shared model blind spot would show. The tool's bad-merge calls must agree with the key on at least 45 of 50, and every disagreement is read.
- **Held out:** a second repo labelled the same way and never looked at while tuning.
- **A team the maintainer knows well:** the report has to match what is already known about its reviews.

## Not in the first version

GitHub app, hosted version, watch and enforce modes, model risk scoring, accounts and billing.

## Spike questions (12 Dec)

1. On 3 public repos from mid-sized companies, how many bad merges are visible through reverts, and how many only through fix follow-ups?
2. Can the wait to first review be read reliably from the API?
3. What share of PRs would a simple policy mark safe?
4. API calls and time for 6 months of one repo.

Answers: in the private checks repo (`notes/spike-2026-12-12.md`). Same-file overlap and a "fix" title word alone are too noisy.
