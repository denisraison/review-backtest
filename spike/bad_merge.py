#!/usr/bin/env python3
"""Bad-merge rule, second version: read what a later PR says where it mentions this one.

A PR is bad if, within 14 days, a later PR reverts it or blames it in the sentence that mentions it
("broke since #N", "regression from #N", "introduced in #N", "undo #N"). A mention with follow-up
wording ("follow-up to #N", "stacked on #N", "builds on #N") is not blame.

Usage: python3 bad_merge.py data/<repo> <sample.json> <key.json>
"""
import glob, json, re, sys
from datetime import datetime, timedelta

WINDOW = timedelta(days=14)
REVERT_TITLE = re.compile(r"^\s*(\w+(\([^)]*\))?!?:\s*)?revert\b", re.I)
BLAME = re.compile(
    r"\b(revert(s|ed|ing)?|undo(es|ne|ing)?|roll(s|ed)?\s*back|back(s|ed)?\s*out|regress(ion|ed|es)?|"
    r"broke(n)?|break(s|ing)?|introduced|caused|fail(s|ed|ing)?\s+(on|since|after)|since\s+\S*#N\b|"
    r"bug\s+(in|from)|didn'?t\s+(quite\s+)?like|fix(es|ed)?\s+(a\s+|the\s+)?(bug|regression|issue|problem)s?\s+(in|from|introduced))",
    re.I,
)
NEUTRAL = re.compile(r"\b(follow[- ]?up\s+(to|on|for|of)|stacked\s+on|builds?\s+on|part\s+of|split\s+(out\s+)?from|depends\s+on|continu(es|ation\s+of))\b", re.I)


def ts(s):
    return datetime.fromisoformat(s.replace("Z", "+00:00"))


def load_prs(data_dir):
    prs = {}
    for f in glob.glob(f"{data_dir}/*.json"):
        for p in json.load(open(f))["prs"]:
            prs[p["number"]] = p
    return prs


def sentences_mentioning(text, n):
    ref = re.compile(rf"(#{n}\b|/pull/{n}\b)")
    return [s for s in re.split(r"(?<=[.!?\n])\s+", text) if ref.search(s)]


def verdict(pr, later):
    """(bad, evidence) for one PR given the PRs merged after it. Pure: data in, data out."""
    n, merged = pr["number"], ts(pr["mergedAt"])
    for b in later:
        if not timedelta(0) < ts(b["mergedAt"]) - merged <= WINDOW:
            continue
        text = b["title"] + "\n" + (b.get("body") or "")
        hits = sentences_mentioning(text, n)
        if not hits:
            continue
        if REVERT_TITLE.match(b["title"]) and any(re.search(r"revert", s, re.I) for s in hits + [b["title"]]):
            return True, f'reverted by #{b["number"]}'
        for s in hits:
            s_marked = re.sub(rf"(#{n}\b|/pull/{n}\b)", "#N", s)
            if NEUTRAL.search(s_marked) and not re.search(r"\b(revert|regress|broke|undo)", s_marked, re.I):
                continue
            if BLAME.search(s_marked):
                return True, f'#{b["number"]}: {" ".join(s.split())[:140]}'
    return False, None


def main(data_dir, sample_path, key_path):
    prs = load_prs(data_dir)
    by_time = sorted(prs.values(), key=lambda p: p["mergedAt"])
    key = {e["pr"]: e["label"] == "bad" for e in json.load(open(key_path))}
    sample = [p["number"] for p in json.load(open(sample_path))["prs"]]
    calls, agree = [], 0
    for n in sample:
        bad, ev = verdict(prs[n], by_time)
        agree += bad == key[n]
        calls.append({"pr": n, "bad": bad, "evidence": ev})
        if bad != key[n]:
            print(f'{"false bad" if bad else "missed bad"} #{n}: {ev or ""}')
    print(f"agree with key: {agree} of {len(sample)}")
    json.dump(calls, open("bad_merge_calls.json", "w"), indent=1)


if __name__ == "__main__":
    main(*sys.argv[1:4])
