#!/usr/bin/env python3
"""Bad-merge judge with Gemini Decision 2: one yes/no question per (PR, later PR that mentions it).

A PR is bad if any later PR within 14 days gets >= 0.7, unsure if the highest is between 0.3 and 0.7,
fine otherwise. The model only answers the question; code picks the pairs and decides.
Answers are cached in gemini_cache_<repo>.json (ignored by git) so reruns cost nothing.

PR titles and descriptions go to Google: a private repo is refused unless --allow-private is given,
and every run asks before sending.

Usage: GEMINI_API_KEY=... python3 gemini_merge.py [--allow-private] data/<repo> <sample.json> <key.json>
"""
import json, os, re, subprocess, sys, time, urllib.error, urllib.request
from datetime import timedelta
from concurrent.futures import ThreadPoolExecutor

from bad_merge import WINDOW, load_prs, ts

URL = "https://generativelanguage.googleapis.com/v1beta/decisions"
MODEL = "gemini-decision-2"  # preview, Dec 2026
YES, NO = 0.7, 0.3
# PostHog's merge queue opens a "trunk-merge/pr-N/<uuid>" PR for every PR
QUEUE = re.compile(r"^trunk-merge/")
QUESTION = {"caused": {
    "type": "noul",
    "instructions": "Does `later_pr` revert, undo, or fix a problem that `merged_pr` caused?",
    "criteria": {
        "true_description": "later_pr reverts merged_pr fully or partly, takes back a change it made, or fixes a bug, "
                            "broken test, failed deploy or regression that merged_pr introduced",
        "false_description": "later_pr is a planned follow-up, the next PR in a stack, builds on or extends merged_pr, "
                             "fixes a bug from a different PR, or only mentions merged_pr for context",
    }}}


def pairs(pr, later):
    ref = re.compile(rf"(#{pr['number']}\b|/pull/{pr['number']}\b)")
    m = ts(pr["mergedAt"])
    return [b for b in later
            if timedelta(0) < ts(b["mergedAt"]) - m <= WINDOW and not QUEUE.match(b["title"])
            and ref.search(b["title"] + " " + (b.get("body") or ""))]


def confirm_send(data_dir, count, allow_private):
    """PR text goes to Google: a private repo only with --allow-private, and only after a yes."""
    repo = os.path.basename(data_dir.rstrip("/")).replace("__", "/", 1)
    private = subprocess.run(["gh", "api", f"repos/{repo}", "--jq", ".private"], capture_output=True, text=True).stdout.strip()
    if private not in ("false", "true"):
        sys.exit(f"cannot read {repo} with this machine's gh login")
    if private == "true" and not allow_private:
        sys.exit(f"{repo} is private: its PR text would go to Google. Add --allow-private if that is allowed.")
    if count and input(f"Send {count} PR pairs from {repo} to Google? [y/N] ").strip().lower() != "y":
        sys.exit("not sent")


def ask(key, a, b):
    text = (f"merged_pr #{a['number']}: {a['title']}\n{(a.get('body') or '')[:1500]}\n\n"
            f"later_pr #{b['number']}: {b['title']}\n{(b.get('body') or '')[:3000]}")
    body = json.dumps({"model": MODEL, "input": text, "questions": QUESTION}).encode()
    req = urllib.request.Request(URL, body, {"x-goog-api-key": key, "Content-Type": "application/json"})
    for attempt in range(4):
        try:
            res = json.load(urllib.request.urlopen(req, timeout=60))
            return res["answers"]["caused"]["noul"], res["usage"]["total_input_tokens"]
        except urllib.error.HTTPError as err:
            if err.code != 429 and err.code < 500:
                raise SystemExit(f"Gemini {err.code} for {a['number']} -> {b['number']}: {err.read()[:300]}")
            time.sleep(float(err.headers.get("retry-after") or 2 ** attempt))
    raise SystemExit(f"Gemini failed for {a['number']} -> {b['number']}")


def judge(data_dir, numbers, prs, allow_private):
    """{pr: (call, top score, best later PR)} for the given PR numbers, asking only what is not cached."""
    key = os.environ.get("GEMINI_API_KEY") or sys.exit("GEMINI_API_KEY is not set")
    later = sorted(prs.values(), key=lambda p: p["mergedAt"])
    cache_path = f"gemini_cache_{os.path.basename(data_dir.rstrip('/'))}.json"
    cache = json.load(open(cache_path)) if os.path.exists(cache_path) else {}
    todo = [(n, b) for n in numbers for b in pairs(prs[n], later) if f"{n}-{b['number']}" not in cache]
    confirm_send(data_dir, len(todo), allow_private)
    tokens = 0
    with ThreadPoolExecutor(8) as pool:
        for (n, b), (p, t) in zip(todo, pool.map(lambda x: ask(key, prs[x[0]], x[1]), todo)):
            cache[f"{n}-{b['number']}"] = p
            tokens += t
    json.dump(cache, open(cache_path, "w"), indent=1)
    if todo:
        print(f"{len(todo)} new requests, {tokens} input tokens", file=sys.stderr)
    calls = {}
    for n in numbers:
        scores = {k.split("-")[1]: v for k, v in cache.items() if k.split("-")[0] == str(n)}
        top = max(scores.values(), default=0.0)
        best = max(scores, key=lambda k: scores[k]) if scores else None
        calls[n] = ("bad" if top >= YES else "fine" if top <= NO else "unsure", top, best)
    return calls


def main(args):
    allow_private = args[:1] == ["--allow-private"]
    data_dir, sample_path, key_path = args[1:4] if allow_private else args[:3]
    prs = load_prs(data_dir)
    sample = [p["number"] for p in json.load(open(sample_path))["prs"]]
    truth = {e["pr"]: e["label"] == "bad" for e in json.load(open(key_path))}
    calls = judge(data_dir, sample, prs, allow_private)
    agree = unsure = hard = 0
    for n in sample:
        call, top, best = calls[n]
        unsure += call == "unsure"
        ok = call == ("bad" if truth[n] else "fine")
        agree += ok
        hard += not ok and call != "unsure"
        if not ok:
            print(f"#{n}: gemini {call} (top {top:.2f} via #{best}), key {'bad' if truth[n] else 'fine'}")
    print(f"agree with key: {agree} of {len(sample)}, hard errors {hard}, unsure {unsure}")


if __name__ == "__main__":
    main(sys.argv[1:])
