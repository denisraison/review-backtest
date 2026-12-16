#!/usr/bin/env python3
"""Backtest report for one repo, run on the machine that holds the data.

Runs a bad-merge judge on every PR merged at least 14 days before the as-of day: the plain rule
(bad_merge.py, no model, nothing sent anywhere) or, with --judge gemini, Gemini Decision 2
(gemini_merge.py: PR text goes to Google, a private repo needs --allow-private, and it asks first).
Prints every PR called bad, with the evidence, so the maintainer can check it against what they
remember; rates by author kind; and how the simple skip-review policy (small, green, no sensitive
paths) would have done, with a 95% Wilson upper bound. Rates are floors: a fix that never names the
PR it fixes is not seen.

Usage: python3 local_report.py [--judge rule|gemini] [--allow-private] data/<owner__repo> [as-of YYYY-MM-DD]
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


def main(args):
    judge_with, allow_private = "rule", False
    while args and args[0].startswith("--"):
        if args[0] == "--judge":
            judge_with, args = args[1], args[2:]
        elif args[0] == "--allow-private":
            allow_private, args = True, args[1:]
        else:
            sys.exit(f"unknown option {args[0]}")
    if judge_with not in ("rule", "gemini") or not args:
        sys.exit(__doc__)
    data_dir, as_of = args[0], (args[1] if len(args) > 1 else None)
    name = os.path.basename(data_dir.rstrip("/"))
    prs = load_prs(data_dir)
    if not prs:
        sys.exit(f"no PRs in {data_dir}; run fetch.py first")
    end = datetime.fromisoformat(as_of).replace(tzinfo=timezone.utc) if as_of else datetime.now(timezone.utc)
    later = sorted(prs.values(), key=lambda p: p["mergedAt"])
    # only PRs whose 14-day window is complete
    cohort = [p for p in later if ts(p["mergedAt"]) <= end - WINDOW]
    if not cohort:
        print(f"{name}: no PR merged at least 14 days before {end.date()}, nothing to report")
        return
    unsure = []
    if judge_with == "gemini":
        from gemini_merge import judge
        found = judge(data_dir, [p["number"] for p in cohort], prs, allow_private)
        calls = {n: (call == "bad", f"top {top:.2f} via #{best}") for n, (call, top, best) in found.items()}
        unsure = [p for p in cohort if found[p["number"]][0] == "unsure"]
    else:
        calls = {p["number"]: verdict(p, later) for p in cohort}
    bad = [p for p in cohort if calls[p["number"]][0]]
    print(f"{name}: {len(cohort)} merged PRs with a full 14-day window, "
          f"{cohort[0]['mergedAt'][:10]} to {cohort[-1]['mergedAt'][:10]}")
    print(f"Judge: {'Gemini Decision 2 (gemini-decision-2)' if judge_with == 'gemini' else 'the plain rule, no model'}\n")
    print(f"Called bad: {rate(len(bad), len(cohort))}")
    for p in bad:
        print(f"  #{p['number']} {p['title'][:70]}\n      {calls[p['number']][1]}")
    if unsure:
        print(f"Unsure: {len(unsure)}")
        for p in unsure:
            print(f"  #{p['number']} {p['title'][:70]}")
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
    if judge_with == "rule":
        print("The plain rule also misses fixes worded without blame (1 of 4 found on a held-out key); --judge gemini finds more.")


if __name__ == "__main__":
    main(sys.argv[1:])
