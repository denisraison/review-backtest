#!/usr/bin/env python3
"""Bad-merge rule with Gemini Decision 2: the same question, pairs and bands as jev_merge.py.

A PR is bad if any later PR within 14 days gets >= 0.7, unsure if the highest is between 0.3 and 0.7,
fine otherwise. The model only answers the question; code picks the pairs and decides.
Answers are cached in gemini_cache_<repo>.json so reruns cost nothing.

Usage: GEMINI_API_KEY=... python3 gemini_merge.py data/<repo> <sample.json> <key.json>
"""
import json, os, sys, time, urllib.error, urllib.request
from concurrent.futures import ThreadPoolExecutor

from bad_merge import load_prs
from jev_merge import NO, YES, confirm_send, pairs

URL = "https://generativelanguage.googleapis.com/v1beta/decisions"
MODEL = "gemini-decision-2"  # preview, Dec 2026
QUESTION = {"caused": {
    "type": "noul",
    "instructions": "Does `later_pr` revert, undo, or fix a problem that `merged_pr` caused?",
    "criteria": {
        "true_description": "later_pr reverts merged_pr fully or partly, takes back a change it made, or fixes a bug, "
                            "broken test, failed deploy or regression that merged_pr introduced",
        "false_description": "later_pr is a planned follow-up, the next PR in a stack, builds on or extends merged_pr, "
                             "fixes a bug from a different PR, or only mentions merged_pr for context",
    }}}


def ask(key, a, b):
    text = (f"merged_pr #{a['number']}: {a['title']}\n{(a.get('body') or '')[:1500]}\n\n"
            f"later_pr #{b['number']}: {b['title']}\n{(b.get('body') or '')[:3000]}")
    body = json.dumps({"model": MODEL, "input": text, "questions": QUESTION}).encode()
    req = urllib.request.Request(URL, body, {"x-goog-api-key": key, "Content-Type": "application/json"})
    for attempt in range(4):
        try:
            started = time.monotonic()
            res = json.load(urllib.request.urlopen(req, timeout=60))
            return res["answers"]["caused"]["noul"], res["usage"]["total_input_tokens"], time.monotonic() - started
        except urllib.error.HTTPError as err:
            if err.code != 429 and err.code < 500:
                raise SystemExit(f"Gemini {err.code} for {a['number']} -> {b['number']}: {err.read()[:300]}")
            time.sleep(float(err.headers.get("retry-after") or 2 ** attempt))
    raise SystemExit(f"Gemini failed for {a['number']} -> {b['number']}")


def main(data_dir, sample_path, key_path):
    key = os.environ.get("GEMINI_API_KEY") or sys.exit("GEMINI_API_KEY is not set")
    prs = load_prs(data_dir)
    later = sorted(prs.values(), key=lambda p: p["mergedAt"])
    sample = [p["number"] for p in json.load(open(sample_path))["prs"]]
    truth = {e["pr"]: e["label"] == "bad" for e in json.load(open(key_path))}
    cache_path = f"gemini_cache_{os.path.basename(data_dir.rstrip('/'))}.json"
    cache = json.load(open(cache_path)) if os.path.exists(cache_path) else {}
    todo = [(n, b) for n in sample for b in pairs(prs[n], later) if f"{n}-{b['number']}" not in cache]
    confirm_send(data_dir, len(todo), "Google")
    tokens, secs = 0, []
    with ThreadPoolExecutor(8) as pool:
        for (n, b), (p, t, s) in zip(todo, pool.map(lambda x: ask(key, prs[x[0]], x[1]), todo)):
            cache[f"{n}-{b['number']}"] = p
            tokens += t
            secs.append(s)
    json.dump(cache, open(cache_path, "w"), indent=1)
    agree = unsure = hard = 0
    for n in sample:
        scores = {k.split("-")[1]: v for k, v in cache.items() if k.split("-")[0] == str(n)}
        top = max(scores.values(), default=0.0)
        call = "bad" if top >= YES else "fine" if top <= NO else "unsure"
        unsure += call == "unsure"
        ok = call == ("bad" if truth[n] else "fine")
        agree += ok
        hard += not ok and call != "unsure"
        if not ok:
            best = max(scores, key=scores.get) if scores else None
            print(f"#{n}: gemini {call} (top {top:.2f} via #{best}), key {'bad' if truth[n] else 'fine'}")
    median = sorted(secs)[len(secs) // 2] if secs else 0
    print(f"agree with key: {agree} of {len(sample)}, hard errors {hard}, unsure {unsure}; "
          f"{len(todo)} new requests, {tokens} input tokens, median {median:.2f}s per request")


if __name__ == "__main__":
    main(*sys.argv[1:4])
