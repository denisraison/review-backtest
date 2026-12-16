#!/usr/bin/env python3
"""Bad-merge rule with Jev (TypeSafe): one yes/no question per (PR, later PR that mentions it).

A PR is bad if any later PR within 14 days gets >= 0.7, unsure if the highest is between 0.3 and 0.7
(TypeSafe's bands), fine otherwise. Jev only answers the question; code picks the pairs and decides.
Answers are cached in jev_cache_<repo>.json so reruns cost nothing.

Usage: TYPESAFE_API_KEY=... python3 jev_merge.py data/<repo> <sample.json> <key.json>
"""
import json, os, re, subprocess, sys, time, urllib.error, urllib.request
from concurrent.futures import ThreadPoolExecutor

from bad_merge import WINDOW, load_prs, ts

JEV_URL = "https://api.typesafe.ai/v1/systemone"
MODEL = "jev-1.14.0"  # pinned, same as mail-organizer
YES, NO = 0.7, 0.3
# PostHog's merge queue opens a "trunk-merge/pr-N/<uuid>" PR for every PR
QUEUE = re.compile(r"^trunk-merge/")
QUESTION = {"caused": {
    "type": "noul",
    "instructions": "Does `later_pr` revert, undo, or fix a problem that `merged_pr` caused?",
    "criteria": {
        "true": "later_pr reverts merged_pr fully or partly, takes back a change it made, or fixes a bug, "
                "broken test, failed deploy or regression that merged_pr introduced",
        "false": "later_pr is a planned follow-up, the next PR in a stack, builds on or extends merged_pr, "
                 "fixes a bug from a different PR, or only mentions merged_pr for context",
    }}}


def pairs(pr, later):
    ref = re.compile(rf"(#{pr['number']}\b|/pull/{pr['number']}\b)")
    m = ts(pr["mergedAt"])
    return [b for b in later
            if timedelta_ok(ts(b["mergedAt"]) - m) and not QUEUE.match(b["title"])
            and ref.search(b["title"] + " " + (b.get("body") or ""))]


def confirm_send(data_dir, count, host):
    """Model judges send PR titles and bodies to another company: public repos only, and only after a yes."""
    repo = os.path.basename(data_dir.rstrip("/")).replace("__", "/", 1)
    private = subprocess.run(["gh", "api", f"repos/{repo}", "--jq", ".private"], capture_output=True, text=True).stdout.strip()
    if private != "false":
        sys.exit(f"{repo} is private or unreadable: its PR text must not go to {host}. Use local_report.py.")
    if count and input(f"Send {count} PR pairs from {repo} to {host}? [y/N] ").strip().lower() != "y":
        sys.exit("not sent")


def timedelta_ok(dt):
    return dt.total_seconds() > 0 and dt <= WINDOW


def ask(key, a, b):
    state = {"merged_pr": {"number": a["number"], "title": a["title"], "description": (a.get("body") or "")[:1500]},
             "later_pr": {"number": b["number"], "title": b["title"], "description": (b.get("body") or "")[:3000]}}
    body = json.dumps({"model": MODEL, "state": state, "questions": QUESTION}).encode()
    req = urllib.request.Request(JEV_URL, body, {"Authorization": f"Bearer {key}", "Content-Type": "application/json"})
    for attempt in range(4):
        try:
            res = json.load(urllib.request.urlopen(req, timeout=60))
            return res["answers"]["caused"]["noul"], res["usage"]["input_tokens"]
        except urllib.error.HTTPError as err:
            if err.code != 429 and err.code < 500:
                raise
            time.sleep(float(err.headers.get("retry-after") or 2 ** attempt))
    raise SystemExit(f"Jev failed for {a['number']} -> {b['number']}")


def main(data_dir, sample_path, key_path):
    key = os.environ.get("TYPESAFE_API_KEY") or sys.exit("TYPESAFE_API_KEY is not set")
    prs = load_prs(data_dir)
    later = sorted(prs.values(), key=lambda p: p["mergedAt"])
    sample = [p["number"] for p in json.load(open(sample_path))["prs"]]
    truth = {e["pr"]: e["label"] == "bad" for e in json.load(open(key_path))}
    cache_path = f"jev_cache_{os.path.basename(data_dir.rstrip('/'))}.json"
    cache = json.load(open(cache_path)) if os.path.exists(cache_path) else {}
    todo = [(n, b) for n in sample for b in pairs(prs[n], later) if f"{n}-{b['number']}" not in cache]
    confirm_send(data_dir, len(todo), "TypeSafe")
    tokens = 0
    with ThreadPoolExecutor(8) as pool:
        for (n, b), (p, t) in zip(todo, pool.map(lambda x: ask(key, prs[x[0]], x[1]), todo)):
            cache[f"{n}-{b['number']}"] = p
            tokens += t
    json.dump(cache, open(cache_path, "w"), indent=1)
    agree = unsure = 0
    for n in sample:
        scores = {k.split("-")[1]: v for k, v in cache.items() if k.split("-")[0] == str(n)}
        top = max(scores.values(), default=0.0)
        call = "bad" if top >= YES else "fine" if top <= NO else "unsure"
        unsure += call == "unsure"
        ok = call == ("bad" if truth[n] else "fine")
        agree += ok
        if not ok:
            best = max(scores, key=scores.get) if scores else None
            print(f"#{n}: jev {call} (top {top:.2f} via #{best}), key {'bad' if truth[n] else 'fine'}")
    print(f"agree with key: {agree} of {len(sample)}, unsure {unsure}; {len(todo)} new requests, {tokens} input tokens")


if __name__ == "__main__":
    main(*sys.argv[1:4])
