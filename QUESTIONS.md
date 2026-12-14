# Questions

Task 1 is complete with the recommended option in each case. Say if one should change.

## 1. How should "more than 30 reviews" be detected? (task 1)

The spec's query asks for 30 reviews with no "there are more" flag.

- **a.** Flag a PR `truncated` when 30 reviews come back. (built)
- **b.** Add `pageInfo{hasNextPage}` to `reviews` in the query, and re-record the fixtures.

Recommendation: **a** now, **b** at the next re-record. `a` also flags PRs with exactly 30 reviews (9 recorded PRs have 30), which can only keep a PR from passing a rule.

## 2. Should `fetch` retry failed GitHub calls? (task 1)

The spec gives retries for Jev, not for GitHub. A 6-month run on a large repo is hundreds of calls.

- **a.** No retry: the stage fails, and a rerun reuses the saved days. (built)
- **b.** Up to 4 attempts on 502, 503, 504 and secondary rate limits (403 or 429 with `retry-after`).

Recommendation: **b**. With `a`, a rerun after midnight UTC also needs `--as-of` set to the old date, or it stops.

## 3. What if `--as-of` is after today? (task 1)

- **a.** Bad argument, exit 2. (built)
- **b.** Allow it.

Recommendation: **a**. A future day would be saved empty and reused later.

## 4. What is "as-of minus months" at a month end? (task 1)

- **a.** The last day of the shorter month: 31 Aug minus 6 is 28 Feb. (built)
- **b.** Go's `AddDate`, which rolls over to 3 Mar.

Recommendation: **a**, the usual meaning of calendar months.

## 5. Where do the fetch tests and hand-built edge cases come from? (task 1)

The spec lists no `fetch` tests, and `tests/fixtures/` has only recorded pages, not the dozen hand-built edge cases.

- **a.** Tests derived from the `fetch` section, with small inline responses for split days, rate limit, repeats and failures. (built)
- **b.** You add the hand-built fixtures, and a later task moves the tests onto them.

Recommendation: **a**, unless later stages need shared edge cases.

## 6. Which task builds the release binaries? (tasks)

Part 1 asks for a GitHub Action that builds release binaries, and for the module path `github.com/<org>/review-backtest`. No task covers the Action, agents may not edit `.github/`, and the org is still open, so the module is still `review-backtest`.

- **a.** You add the Action and set the path once the name is decided. (assumed)
- **b.** Add a task for it.

Recommendation: **a**.

## 7. Small choices to confirm (task 1)

- One extra GraphQL call before fetching checks that the repo is readable and counts the window's PRs for the API-call estimate. Search alone returns nothing, not an error, for a missing repo.
- A day file is a JSON array of `record.PR` (`internal/record`), sorted by number, without repeats.
- `version` in `run.json` is `dev` unless set with `-ldflags "-X main.version=..."`.
