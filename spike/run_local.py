#!/usr/bin/env python3
"""Backtest private repos entirely on this machine: fetch the last N months of merged PRs with this
machine's own `gh` login, then run the plain rule and print the report. No model is called and nothing
is sent anywhere but GitHub, unless --judge gemini is given. The data stays in spike/data/ (ignored by git); delete it when done.

Usage: python3 spike/run_local.py [--months 6] [--days-per-request 7] [--judge gemini [--allow-private]] owner/repo [...]
(Python 3.12 or later). --judge gemini sends PR titles and descriptions to Google (needs GEMINI_API_KEY).
"""
import os, subprocess, sys
from datetime import date, timedelta

HERE = os.path.dirname(os.path.abspath(__file__))


def main(args):
    # A week per GitHub request: a few seconds each, so 6 months is about 26 requests a repo.
    # A repo merging over 1000 PRs in a week stops with a message; rerun with fewer days.
    months, days, report_flags = 6, 7, []
    while args and args[0].startswith("--"):
        if args[0] == "--months":
            months, args = int(args[1]), args[2:]
        elif args[0] == "--days-per-request":
            days, args = int(args[1]), args[2:]
        elif args[0] == "--judge":
            report_flags, args = report_flags + args[:2], args[2:]
        elif args[0] == "--allow-private":
            report_flags, args = report_flags + args[:1], args[1:]
        else:
            sys.exit(f"unknown option {args[0]}")
    if not args:
        sys.exit(__doc__)
    end = date.today()
    start = end - timedelta(days=round(months * 30.44))
    for repo in args:
        print(f"== fetching {repo}, {start} to {end}", flush=True)
        subprocess.run([sys.executable, "fetch.py", repo, start.isoformat(), end.isoformat(), "25", str(days)], cwd=HERE, check=True)
    for repo in args:
        print(flush=True)
        subprocess.run([sys.executable, "local_report.py", *report_flags, f"data/{repo.replace('/', '__')}"], cwd=HERE, check=True)


if __name__ == "__main__":
    main(sys.argv[1:])
