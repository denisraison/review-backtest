#!/usr/bin/env python3
"""Backtest private repos entirely on this machine: fetch the last N months of merged PRs with this
machine's own `gh` login, then run the plain rule and print the report. No model is called and nothing
is sent anywhere but GitHub. The data stays in spike/data/ (ignored by git); delete it when done.

Usage: python3 spike/run_local.py [--months 6] owner/repo [owner/repo ...]   (Python 3.12 or later)
"""
import os, subprocess, sys
from datetime import date, timedelta

HERE = os.path.dirname(os.path.abspath(__file__))


def main(args):
    months = 6
    if args[:1] == ["--months"]:
        months, args = int(args[1]), args[2:]
    if not args:
        sys.exit(__doc__)
    end = date.today()
    start = end - timedelta(days=round(months * 30.44))
    for repo in args:
        print(f"== fetching {repo}, {start} to {end}", flush=True)
        subprocess.run([sys.executable, "fetch.py", repo, start.isoformat(), end.isoformat(), "25", "1"], cwd=HERE, check=True)
    for repo in args:
        print(flush=True)
        subprocess.run([sys.executable, "local_report.py", f"data/{repo.replace('/', '__')}"], cwd=HERE, check=True)


if __name__ == "__main__":
    main(sys.argv[1:])
