#!/usr/bin/env python3
"""Compute spike metrics from data/<repo>/*.json. Prints JSON to results.json and writes sample files."""
import json, glob, re, sys, random, statistics, math, datetime, collections
from datetime import datetime as D, timedelta
def ts(s): return D.fromisoformat(s.replace("Z","+00:00")) if s else None
AGENT_LOGIN = re.compile(r"^(copilot|copilot-swe-agent|devin-ai-integration|cursor|cursoragent|claude|codex|openai-codex|chatgpt-codex-connector|google-labs-jules|jules|sweep-ai|codegen-sh|factory-droid|amp)(\[bot\])?$", re.I)
AGENT_BRANCH = re.compile(r"^(copilot|cursor|claude|codex|devin|jules|droid|openai)[/-]", re.I)
AGENT_LABEL = re.compile(r"(claude|copilot|codex|devin|cursor|ai-generated|agent)", re.I)
AGENT_TEXT = re.compile(r"(Co-authored-by:[^\n]*(claude|copilot|cursor|devin|codex|noreply@anthropic\.com)|Generated with \[?Claude Code|Created by (Cursor|Devin)|cursor\.com/agents|app\.devin\.ai|chatgpt\.com/codex)", re.I)
SENSITIVE = re.compile(r"(migration|/auth|^auth|authn|authz|oauth|saml|sso|billing|payment|stripe|security|permission|secret|credential|infra|terraform|helm|kubernetes|k8s|docker|\.github/workflows|\.github/actions|deploy|rbac|encrypt)", re.I)
LOCK = re.compile(r"(lock|\.snap$|snapshots?/|\.ambr$|generated|openapi\.json|schema\.json)", re.I)
FIX = re.compile(r"\b(fix(es|ed)?|hotfix|bug(fix)?)\b", re.I)
def load(repo):
    prs={}
    for f in glob.glob(f"data/{repo.replace('/','__')}/*.json"):
        for p in json.load(open(f))["prs"]:
            prs[p["number"]]=p
    return prs
def kind(p):
    a=p["author"] or {}; login=a.get("login") or "ghost"
    labels=[l["name"] for l in p["labels"]["nodes"]]
    txt=(p.get("body") or "")+"\n"+((p.get("mergeCommit") or {}).get("messageBody") or "")
    why=None
    if AGENT_LOGIN.match(login): why="login"
    elif AGENT_BRANCH.match(p["headRefName"]): why="branch"
    elif any(AGENT_LABEL.search(l) for l in labels): why="label"
    elif AGENT_TEXT.search(txt): why="text"
    if why: return "agent",why
    if a.get("__typename")=="Bot" or login.endswith("[bot]"): return "bot","login"
    return "person","login"
def wilson_upper(k,n,z=1.96):
    if n==0: return None
    ph=k/n; d=1+z*z/n
    c=ph+z*z/(2*n); m=z*math.sqrt(ph*(1-ph)/n+z*z/(4*n*n))
    return (c+m)/d
def pct(x): return None if x is None else round(100*x,2)
# GraphQL review authors come without "[bot]", so bots are listed by name (found as the top reviewers by count)
BOT_NAMES={"stamphog","parameterai","posthog-security-review-bot","veria-ai","posthog","sentry-junior","sentry-warden","sentry","cursor","claude","github-actions","dependabot","renovate","codecov","getsantry","sentry-release-bot","inkeep"}
BOT_RE=re.compile(r"(copilot|coderabbit|graphite|greptile|\[bot\]$|-bot$|devin-ai|chatgpt-codex)",re.I)
def is_bot(l): return l.lower() in BOT_NAMES or bool(BOT_RE.search(l))
def wait(p):
    au=(p["author"] or {}).get("login")
    ev=[ts(e["createdAt"]) for e in p["ready"]["nodes"] if e["__typename"]=="ReadyForReviewEvent"]
    start=min(ev) if ev else ts(p["createdAt"])
    revs=[r for r in p["reviews"]["nodes"] if r["author"] and r["author"]["login"]!=au and r["submittedAt"]]
    if not revs: return None,None,start
    def first(rs): return min(ts(r["submittedAt"]) for r in rs) if rs else None
    anyr=first(revs); hum=first([r for r in revs if not is_bot(r["author"]["login"])])
    return anyr,hum,start
def hours(a,b): return (a-b).total_seconds()/3600
def analyze(repo,cohort_from,cohort_to,rng):
    prs=load(repo); nums=sorted(prs)
    cf,ct=ts(cohort_from+"T00:00:00Z"),ts(cohort_to+"T23:59:59Z")
    allp=[prs[n] for n in nums]
    for p in allp: p["_m"]=ts(p["mergedAt"]); p["_files"]=[f["path"] for f in p["files"]["nodes"]]
    cohort=[p for p in allp if cf<=p["_m"]<=ct]
    out={"repo":repo,"fetched_prs":len(allp),"cohort_from":cohort_from,"cohort_to":cohort_to,"cohort":len(cohort)}
    # 1 kinds
    kc=collections.Counter(); why=collections.Counter()
    for p in cohort:
        k,w=kind(p); p["_kind"]=k; kc[k]+=1
        if k=="agent": why[w]+=1
    for p in allp:
        if "_kind" not in p: p["_kind"]=kind(p)[0]
    out["kinds"]=dict(kc); out["agent_detected_by"]=dict(why)
    out["top_bot_logins"]=collections.Counter((p["author"] or {}).get("login") for p in cohort if p["_kind"]=="bot").most_common(6)
    # 2 reverts
    bytitle={}
    for p in allp:
        t=re.sub(r"\s*\(#\d+\)\s*$","",p["title"]).strip(); bytitle.setdefault(t,[]).append(p)
    reverted={}  # target number -> (revert pr, days)
    revert_prs=[p for p in allp if re.match(r"\s*(\w+(\([^)]*\))?!?:\s*)?revert\b",p["title"],re.I)]
    revert_body=[p for p in allp if p not in revert_prs and re.search(r"\b(reverts?|reverting)\b[^\n]{0,40}#\d+",(p.get("body") or ""),re.I)]
    link_stats={"revert_title_prs":len(revert_prs),"body_says_reverts":len(revert_body)}
    unresolved=0
    for r in revert_prs+revert_body:
        tgts=set()
        for n in re.findall(r"#(\d+)",r["title"]+" "+(r.get("body") or "")[:600]):
            n=int(n)
            if n!=r["number"] and n in prs: tgts.add(n)
        m=re.match(r'\s*(?:\w+(?:\([^)]*\))?!?:\s*)?revert\s+"?(.*?)"?\s*(\(#\d+\))?\s*$',r["title"],re.I)
        if not tgts and m:
            for q in bytitle.get(re.sub(r"\s*\(#\d+\)\s*$","",m.group(1)).strip(),[]):
                if q["number"]!=r["number"]: tgts.add(q["number"])
        if not tgts: unresolved+=1
        for n in tgts:
            if prs[n]["_m"]<r["_m"]:
                d=(r["_m"]-prs[n]["_m"]).total_seconds()/86400
                if n not in reverted or d<reverted[n][1]: reverted[n]=(r["number"],d)
    out["revert"]=link_stats|{"unresolved_target_in_data":unresolved}
    cr={n:v for n,v in reverted.items() if cf<=prs[n]["_m"]<=ct}
    out["cohort_reverted"]=len(cr)
    out["cohort_reverted_within"]={f"{d}d":sum(1 for v in cr.values() if v[1]<=d) for d in (1,3,7,14)}
    out["revert_examples"]=[(n,v[0],round(v[1],2)) for n,v in sorted(cr.items(),key=lambda x:x[1][1])[:8]]
    # 3 fix followups
    byfile=collections.defaultdict(list)
    for p in allp:
        for f in p["_files"]:
            if not LOCK.search(f): byfile[f].append(p)
    def fixsig(p):
        if re.match(r"\s*(\w+(\([^)]*\))?!?:\s*)?revert",p["title"],re.I): return None
        labs=[l["name"].lower() for l in p["labels"]["nodes"]]
        if FIX.search(p["title"]): return "title"
        if any("bug" in l for l in labs): return "label"
        for i in p["closingIssuesReferences"]["nodes"]:
            if any("bug" in l["name"].lower() for l in i["labels"]["nodes"]): return "issue-bug"
        return None
    for p in allp: p["_fix"]=fixsig(p)
    W=timedelta(days=14)
    def follow(a,direction):
        res={}
        for f in a["_files"]:
            if LOCK.search(f): continue
            for b in byfile[f]:
                if b["number"]==a["number"] or not b["_fix"]: continue
                dt=(b["_m"]-a["_m"])*direction
                if timedelta(0)<dt<=W: res.setdefault(b["number"],set()).add(f)
        return res
    fx={}; ctrl=0; explicit={}
    for a in cohort:
        r=follow(a,1)
        if r: fx[a["number"]]=r
        if follow(a,-1): ctrl+=1
        ex=[n for n in r if re.search(rf"(#{a['number']}\b|/pull/{a['number']}\b)",(prs[n]["title"]+" "+(prs[n].get("body") or "")))]
        if ex: explicit[a["number"]]=ex
    nf=len(fx); both=len(set(fx)&set(cr))
    out["fix_followups"]={"cohort_prs_with_same_file_fix_within14d":nf,"share_pct":pct(nf/len(cohort)),
        "control_same_files_fix_in_14d_BEFORE_pct":pct(ctrl/len(cohort)),
        "explicit_reference_to_pr_number":len(explicit),"also_reverted":both,
        "fix_pr_share_of_all_pct":pct(sum(1 for p in allp if p["_fix"])/len(allp)),
        "fix_signal_kinds":dict(collections.Counter(p["_fix"] for p in allp if p["_fix"]))}
    out["bad_any"]=len(set(fx)|set(cr))
    out["only_fixfollow_not_revert"]=len(set(fx)-set(cr))
    # sample for manual judgement
    pairs=[(a,b) for a,r in fx.items() for b in r]
    rng.shuffle(pairs)
    # ensure 10 distinct a
    seen=set(); samp=[]
    for a,b in pairs:
        if a in seen: continue
        seen.add(a); samp.append((a,b,sorted(fx[a][b])[:3]))
        if len(samp)==10: break
    out["sample"]=[{"a":a,"a_title":prs[a]["title"],"a_url":prs[a]["url"],"b":b,"b_title":prs[b]["title"],"b_url":prs[b]["url"],"files":fs,"b_body":(prs[b].get("body") or "")[:350].replace("\n"," "),"a_body":(prs[a].get("body") or "")[:250].replace("\n"," ")} for a,b,fs in samp]
    # 4 wait
    w_any=[];w_h=[];noreview=0;neg=0;nohum=0;trunc=0;ready_ev=0;selfrev=0
    for p in cohort:
        anyr,hum,start=wait(p)
        if p["reviews"]["nodes"] and len(p["reviews"]["nodes"])>=30: trunc+=1
        if any(e["__typename"]=="ReadyForReviewEvent" for e in p["ready"]["nodes"]): ready_ev+=1
        p["_waith"]=None
        if anyr is None: noreview+=1; p["_wait"]=None; continue
        h=hours(anyr,start)
        if h<0: neg+=1
        p["_wait"]=max(h,0); w_any.append(max(h,0))
        if hum: p["_waith"]=max(hours(hum,start),0); w_h.append(p["_waith"])
        else: nohum+=1
    st=lambda xs:{"n":len(xs),"median_h":round(statistics.median(xs),2) if xs else None,"mean_h":round(statistics.mean(xs),2) if xs else None,"p90_h":round(sorted(xs)[int(.9*len(xs))-1],2) if xs else None}
    out["wait"]={"any_reviewer":st(w_any),"human_only":st(w_h),"merged_without_any_review":noreview,"merged_without_human_review":len(cohort)-len(w_h),"no_human_review_pct":pct((len(cohort)-len(w_h))/len(cohort)),"no_review_pct":pct(noreview/len(cohort)),"merged_with_only_bot_reviews":nohum,"review_before_ready_negative_clamped":neg,"with_ready_for_review_event":ready_ev,"reviews_list_truncated_at_30":trunc}
    nrp=collections.Counter(p["_kind"] for p in cohort if p["_wait"] is None)
    out["wait"]["no_review_by_kind"]=dict(nrp)
    for k in ("person","agent","bot"):
        g=[p for p in cohort if p["_kind"]==k]
        out["wait"]["human_only_"+k]=st([p["_waith"] for p in g if p["_waith"] is not None])|{"prs":len(g),"no_human_review":sum(1 for p in g if p["_waith"] is None)}
    # 5 policy
    def passes(p,checks=True):
        if p["additions"]+p["deletions"]>=50: return False
        if p["files"]["pageInfo"]["hasNextPage"]: return False
        if any(SENSITIVE.search(f) for f in p["_files"]): return False
        if checks:
            c=p["commits"]["nodes"]; s=c[0]["commit"]["statusCheckRollup"] if c else None
            if not s or s["state"]!="SUCCESS": return False
        return True
    out["checks_state"]=dict(collections.Counter(((p["commits"]["nodes"][0]["commit"]["statusCheckRollup"] or {}).get("state") if p["commits"]["nodes"] else None) for p in cohort))
    def polinfo(fn,label):
        g=[p for p in cohort if fn(p)]
        n=len(g); rv=sum(1 for p in g if p["number"] in cr); fxs=sum(1 for p in g if p["number"] in fx); ex=sum(1 for p in g if p["number"] in explicit)
        bad_loose=sum(1 for p in g if p["number"] in cr or p["number"] in fx); bad_strict=sum(1 for p in g if p["number"] in cr or p["number"] in explicit)
        ws=[p["_waith"] for p in g if p["_waith"] is not None]
        return {"policy":label,"pass_n":n,"pass_pct":pct(n/len(cohort)),"reverted":rv,"same_file_fix":fxs,"explicit_ref_fix":ex,
          "bad_strict(revert|explicit)":bad_strict,"wilson95_upper_strict_pct":pct(wilson_upper(bad_strict,n)),
          "bad_loose(revert|samefile)":bad_loose,"wilson95_upper_loose_pct":pct(wilson_upper(bad_loose,n)),
          "review_hours_back":round(sum(ws),1),"no_human_review_already":sum(1 for p in g if p["_waith"] is None),"median_human_wait_h":round(statistics.median(ws),2) if ws else None,
          "by_kind":dict(collections.Counter(p["_kind"] for p in g))}
    out["policy"]=[polinfo(lambda p:passes(p),"size<50, no sensitive path, checks SUCCESS"),
                   polinfo(lambda p:passes(p,False),"size<50, no sensitive path (checks ignored)"),
                   polinfo(lambda p:passes(p) and p["_kind"]=="person","same, person-authored only")]
    out["_ids"]={"reverted":cr,"fx":{a:sorted(b) for a,b in fx.items()},"explicit":explicit}
    return out
if __name__=="__main__":
    cfg=json.loads(sys.argv[1]); res=[]
    for repo,(a,b) in cfg.items():
        res.append(analyze(repo,a,b,random.Random(12)))
    json.dump(res,open("results.json","w"),indent=1,default=str)
    for r in res:
        r=dict(r); r.pop("_ids"); r.pop("sample"); print(json.dumps(r,indent=1,default=str))
