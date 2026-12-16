#!/usr/bin/env python3
"""Backtest report for one repo, fully local: no model, nothing sent anywhere but GitHub's API (by fetch.py).

Runs the plain bad-merge rule (bad_merge.py) on every PR merged at least 14 days before the as-of day
and prints: every PR it calls bad, with the evidence, so the maintainer can check it against what
they remember; and how the simple skip-review policy (small, green, no sensitive paths) would have
done, with a 95% Wilson upper bound. Rates are floors: a fix that never names the PR is not seen.

Usage: python3 local_report.py data/<owner__repo> [as-of YYYY-MM-DD]
"""
import os, sys
from datetime import datetime, timezone

from analyze import SENSITIVE, kind, wilson_upper
from bad_merge import WINDOW, load_prs, ts, verdict


def passes_policy(p):
    if p["additions"] + p["deletions"] >= 50 or p["files"]["pageInfo"]["hasNextPage"]:
        return False
    if any(SENSITIVE.search(f["path"]) for f in p["files"]["nodes"]):
        return False
    c = p["commits"]["nodes"]
    s = c[0]["commit"]["statusCheckRollup"] if c else None
    return bool(s) and s["state"] == "SUCCESS"


def rate(k, n):
    return f"{k} of {n} ({100 * k / n:.1f}%, at most {100 * wilson_upper(k, n):.1f}% at 95%)" if n else "none"


def main(data_dir, as_of=None):
    prs = load_prs(data_dir)
    if not prs:
        sys.exit(f"no PRs in {data_dir}; run fetch.py first")
    end = datetime.fromisoformat(as_of).replace(tzinfo=timezone.utc) if as_of else datetime.now(timezone.utc)
    later = sorted(prs.values(), key=lambda p: p["mergedAt"])
    # only PRs whose 14-day window is complete
    cohort = [p for p in later if ts(p["mergedAt"]) <= end - WINDOW]
    calls = {p["number"]: verdict(p, later) for p in cohort}
    if not cohort:
        print(f"{os.path.basename(data_dir.rstrip('/'))}: no PR merged at least 14 days before {end.date()}, nothing to report")
        return
    bad = [p for p in cohort if calls[p["number"]][0]]
    print(f"{os.path.basename(data_dir.rstrip('/'))}: {len(cohort)} merged PRs with a full 14-day window, "
          f"{cohort[0]['mergedAt'][:10]} to {cohort[-1]['mergedAt'][:10]}\n")
    print(f"Called bad by the rule: {rate(len(bad), len(cohort))}")
    for p in bad:
        print(f"  #{p['number']} {p['title'][:70]}\n      {calls[p['number']][1]}")
    print()
    by_kind = {}
    for p in cohort:
        by_kind.setdefault(kind(p)[0], []).append(p)
    for k, group in sorted(by_kind.items()):
        print(f"{k:7} {rate(sum(calls[p['number']][0] for p in group), len(group))}")
    small = [p for p in cohort if passes_policy(p)]
    print(f"\nSimple policy (under 50 lines, checks green, no sensitive paths): {len(small)} PRs would have skipped review")
    print(f"  bad among them: {rate(sum(calls[p['number']][0] for p in small), len(small))}")
    print("\nRates are floors: a fix that never names the PR it fixes is not seen.")


if __name__ == "__main__":
    main(*sys.argv[1:3])
