#!/usr/bin/env python3
"""Fetch merged PRs per repo per day slice via gh graphql. Raw JSON to data/<repo>/<day>.json. Counts calls in calls.log."""
import json, subprocess, sys, os, datetime, time
Q = """query($q:String!,$after:String){
 rateLimit{cost remaining}
 search(query:$q,type:ISSUE,first:%d,after:$after){
  issueCount pageInfo{hasNextPage endCursor}
  nodes{... on PullRequest{
   number title url createdAt mergedAt isDraft additions deletions changedFiles headRefName
   body author{login __typename}
   mergedBy{login}
   labels(first:10){nodes{name}}
   files(first:100){pageInfo{hasNextPage} nodes{path}}
   reviews(first:30){nodes{author{login} submittedAt state}}
   ready: timelineItems(itemTypes:[READY_FOR_REVIEW_EVENT,CONVERT_TO_DRAFT_EVENT],first:10){nodes{__typename ... on ReadyForReviewEvent{createdAt} ... on ConvertToDraftEvent{createdAt}}}
   commits(last:1){nodes{commit{statusCheckRollup{state}}}}
   mergeCommit{messageBody}
   closingIssuesReferences(first:5){nodes{number labels(first:10){nodes{name}}}}
  }}}}"""
def call(q, after, n):
    args = ["gh","api","graphql","-f","query="+Q%n,"-f","q="+q]
    if after: args += ["-f","after="+after]
    for attempt in range(4):
        r = subprocess.run(args,capture_output=True,text=True)
        with open("calls.log","a") as f: f.write(f"{time.time()} {q} {after} rc={r.returncode}\n")
        if r.returncode==0:
            return json.loads(r.stdout)
        sys.stderr.write(r.stderr[:300]+"\n"); time.sleep(5*(attempt+1))
    raise SystemExit("failed "+q)
def day_slices(start,end,step=1):
    d=start
    while d<=end:
        hi=min(d+datetime.timedelta(days=step-1),end)
        yield f"{d.isoformat()}..{hi.isoformat()}"; d+=datetime.timedelta(days=step)
def main(repo,start,end,page=25,step=1):
    out=f"data/{repo.replace('/','__')}"; os.makedirs(out,exist_ok=True)
    s=datetime.date.fromisoformat(start); e=datetime.date.fromisoformat(end)
    for day in day_slices(s,e,step):
        fn=f"{out}/{day.replace("..","_")}.json"
        if os.path.exists(fn): continue
        nodes=[]; after=None
        while True:
            r=call(f"repo:{repo} is:pr is:merged merged:{day}", after, page)
            if "errors" in r and "data" not in r: raise SystemExit(str(r)[:500])
            sr=r["data"]["search"]; nodes+= [n for n in sr["nodes"] if n]
            # GitHub search returns at most 1000 results: more would be lost silently.
            if sr["issueCount"]>1000: raise SystemExit(f"{repo} merged over 1000 PRs in {day}: use fewer days per request")
            if not sr["pageInfo"]["hasNextPage"]: break
            after=sr["pageInfo"]["endCursor"]
        json.dump({"day":day,"count":sr["issueCount"],"prs":nodes},open(fn,"w"))
        rem=r["data"]["rateLimit"]["remaining"]
        if rem<400:
            w=subprocess.run(["gh","api","rate_limit","--jq",".resources.graphql.reset"],capture_output=True,text=True).stdout.strip()
            t=int(w)-int(time.time())+5; print("sleeping",t,flush=True); time.sleep(max(t,1))
        print(repo,day,len(nodes),"remaining",r["data"]["rateLimit"]["remaining"],flush=True)
if __name__=="__main__":
    main(sys.argv[1],sys.argv[2],sys.argv[3],int(sys.argv[4]),int(sys.argv[5]))
