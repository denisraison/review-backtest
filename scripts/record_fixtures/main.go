// Command record_fixtures saves real GitHub GraphQL responses for the tests' fake GitHub.
// Denis runs it by hand; build agents never do (they must not make their own test data).
//
//	go run ./scripts/record_fixtures getsentry/sentry 2026-11-02 2026-11-04
//
// Each response page becomes tests/fixtures/github/<owner>__<repo>/<n>.json:
// {"q": search string, "after": cursor or "", "response": the raw GraphQL response}.
// The fake server answers a request by matching its q and after variables.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Same as the spike's fetch query minus closingIssuesReferences (spec, Part 1, fetch).
const query = `query($q:String!,$after:String){
 rateLimit{cost remaining}
 search(query:$q,type:ISSUE,first:25,after:$after){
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
  }}}}`

type page struct {
	Q        string          `json:"q"`
	After    string          `json:"after"`
	Response json.RawMessage `json:"response"`
}

type searchResult struct {
	Data struct {
		Search struct {
			Nodes    []json.RawMessage `json:"nodes"`
			PageInfo struct {
				HasNextPage bool   `json:"hasNextPage"`
				EndCursor   string `json:"endCursor"`
			} `json:"pageInfo"`
		} `json:"search"`
	} `json:"data"`
	Errors json.RawMessage `json:"errors"`
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: record_fixtures owner/repo FROM-DATE TO-DATE")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, "record_fixtures:", err)
		os.Exit(1)
	}
}

func run(repo, from, to string) error {
	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return fmt.Errorf("bad FROM-DATE: %w", err)
	}
	end, err := time.Parse("2006-01-02", to)
	if err != nil {
		return fmt.Errorf("bad TO-DATE: %w", err)
	}
	token, err := githubToken()
	if err != nil {
		return err
	}
	dir := filepath.Join("tests", "fixtures", "github", strings.ReplaceAll(repo, "/", "__"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	n, prs := 0, 0
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		q := fmt.Sprintf("repo:%s is:pr is:merged merged:%s", repo, day.Format("2006-01-02"))
		after := ""
		for {
			raw, res, err := fetchPage(token, q, after)
			if err != nil {
				return err
			}
			n++
			prs += len(res.Data.Search.Nodes)
			out, err := json.MarshalIndent(page{Q: q, After: after, Response: raw}, "", " ")
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%03d.json", n)), out, 0o644); err != nil {
				return err
			}
			if !res.Data.Search.PageInfo.HasNextPage {
				break
			}
			after = res.Data.Search.PageInfo.EndCursor
		}
	}
	fmt.Printf("%s: %d pages, %d merged PRs in %s\n", repo, n, prs, dir)
	return nil
}

func fetchPage(token, q, after string) (json.RawMessage, searchResult, error) {
	vars := map[string]any{"q": q}
	if after != "" {
		vars["after"] = after
	}
	body, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return nil, searchResult{}, err
	}
	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(body))
	if err != nil {
		return nil, searchResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, searchResult{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, searchResult{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, searchResult{}, fmt.Errorf("GitHub answered %d for %q: %s", resp.StatusCode, q, raw)
	}
	var res searchResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, searchResult{}, fmt.Errorf("GitHub sent a body that does not parse for %q: %w", q, err)
	}
	if len(res.Errors) > 0 && string(res.Errors) != "null" {
		return nil, searchResult{}, fmt.Errorf("GitHub returned errors for %q: %s", q, res.Errors)
	}
	return raw, res, nil
}

func githubToken() (string, error) {
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t, nil
	}
	out, err := exec.Command("gh", "auth", "token").Output()
	if err != nil {
		return "", fmt.Errorf("no GITHUB_TOKEN and `gh auth token` failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
