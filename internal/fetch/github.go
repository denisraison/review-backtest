package fetch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"review-backtest/internal/record"
)

const (
	pageSize    = 25
	searchLimit = 1000 // GitHub search returns no more results than this
	lowCalls    = 400
	attempts    = 4
)

// The spike's fetch query minus closingIssuesReferences. The fixtures were recorded with it.
// Page sizes come from the constants, so the truncated flag (node.go) always matches the query.
var searchQuery = fmt.Sprintf(`query($q:String!,$after:String){
 rateLimit{cost remaining}
 search(query:$q,type:ISSUE,first:%d,after:$after){
  issueCount pageInfo{hasNextPage endCursor}
  nodes{... on PullRequest{
   number title url createdAt mergedAt isDraft additions deletions changedFiles headRefName
   body author{login __typename}
   mergedBy{login}
   labels(first:10){nodes{name}}
   files(first:100){pageInfo{hasNextPage} nodes{path}}
   reviews(first:%d){nodes{author{login} submittedAt state}}
   ready: timelineItems(itemTypes:[READY_FOR_REVIEW_EVENT,CONVERT_TO_DRAFT_EVENT],first:10){nodes{__typename ... on ReadyForReviewEvent{createdAt} ... on ConvertToDraftEvent{createdAt}}}
   commits(last:1){nodes{commit{statusCheckRollup{state}}}}
   mergeCommit{messageBody}
  }}}}`, pageSize, maxReviews)

const preflightQuery = `query($owner:String!,$name:String!,$q:String!){
 rateLimit{cost remaining}
 repository(owner:$owner,name:$name){id}
 search(query:$q,type:ISSUE,first:1){issueCount}}`

type client struct {
	url, token string
	progress   io.Writer
	sleep      func(time.Duration)
	resetAt    time.Time // set when few calls are left; the next call waits for it
}

type response struct {
	Data struct {
		RateLimit *struct {
			Remaining int `json:"remaining"`
		} `json:"rateLimit"`
		Repository *struct {
			ID string `json:"id"`
		} `json:"repository"`
		Search *struct {
			IssueCount int `json:"issueCount"`
			PageInfo   struct {
				HasNextPage bool   `json:"hasNextPage"`
				EndCursor   string `json:"endCursor"`
			} `json:"pageInfo"`
			Nodes []*searchNode `json:"nodes"`
		} `json:"search"`
	} `json:"data"`
	Errors []struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"errors"`
}

func (r response) errorText() string {
	var messages []string
	for _, e := range r.Errors {
		messages = append(messages, e.Message)
	}
	return strings.Join(messages, "; ")
}

func (c *client) post(query string, variables map[string]string) (response, error) {
	var out response
	if !c.resetAt.IsZero() {
		// Five spare seconds for clock skew.
		wait := max(time.Until(c.resetAt)+5*time.Second, time.Second)
		fmt.Fprintf(c.progress, "fetch: few GitHub API calls left, sleeping %s until the limit resets\n", wait.Round(time.Second))
		c.sleep(wait)
		c.resetAt = time.Time{}
	}
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return out, err
	}
	resp, raw, err := c.send(body)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("GitHub sent a body that does not parse: %w", err)
	}
	if out.Data.RateLimit != nil && out.Data.RateLimit.Remaining < lowCalls {
		// The query does not ask for the reset time; GitHub sends it as a header.
		reset, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64)
		if err != nil {
			return out, fmt.Errorf("%d GitHub API calls left and no reset time sent", out.Data.RateLimit.Remaining)
		}
		c.resetAt = time.Unix(reset, 0)
	}
	return out, nil
}

// send posts body, trying again while GitHub's answer is one that passes.
func (c *client) send(body []byte) (*http.Response, []byte, error) {
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequest(http.MethodPost, c.url, bytes.NewReader(body))
		if err != nil {
			return nil, nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		resp, err := (&http.Client{Timeout: time.Minute}).Do(req)
		if err != nil {
			return nil, nil, err
		}
		raw, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, nil, err
		}
		if resp.StatusCode == http.StatusOK {
			return resp, raw, nil
		}
		wait, retry := retryWait(resp, attempt)
		if !retry || attempt == attempts {
			return nil, nil, fmt.Errorf("GitHub answered %s: %.300s", resp.Status, raw)
		}
		fmt.Fprintf(c.progress, "fetch: GitHub answered %s, trying again in %s\n", resp.Status, wait)
		c.sleep(wait)
	}
}

// retryWait says whether a failed call is worth repeating and how long to wait first.
func retryWait(resp *http.Response, attempt int) (time.Duration, bool) {
	after, err := strconv.Atoi(resp.Header.Get("Retry-After"))
	given := err == nil && after >= 0
	switch resp.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
	case http.StatusForbidden, http.StatusTooManyRequests:
		// Without retry-after these are not a secondary rate limit.
		if !given {
			return 0, false
		}
	default:
		return 0, false
	}
	if given {
		return time.Duration(after) * time.Second, true
	}
	return time.Second << attempt, true
}

// preflight checks the repository is readable and counts the PRs merged in the window.
func (c *client) preflight(repo, window string) (int, error) {
	owner, name, _ := strings.Cut(repo, "/")
	out, err := c.post(preflightQuery, map[string]string{"owner": owner, "name": name, "q": searchString(repo, window)})
	if err != nil {
		return 0, err
	}
	// A missing or forbidden repository is a null with one of these types; anything else is its own error.
	if len(out.Errors) > 0 && out.Errors[0].Type != "NOT_FOUND" && out.Errors[0].Type != "FORBIDDEN" {
		return 0, fmt.Errorf("GitHub returned errors: %s", out.errorText())
	}
	if out.Data.Repository == nil {
		return 0, fmt.Errorf("repository %s not found or not readable with this token: %s", repo, out.errorText())
	}
	if len(out.Errors) > 0 || out.Data.Search == nil {
		return 0, fmt.Errorf("GitHub returned errors: %s", out.errorText())
	}
	return out.Data.Search.IssueCount, nil
}

func searchString(repo, merged string) string {
	return fmt.Sprintf("repo:%s is:pr is:merged merged:%s", repo, merged)
}

// slice returns the PRs merged from start to end, both included. merged is the
// same range as written in the search; a range over the search limit is halved.
func (c *client) slice(repo, merged string, start, end time.Time) ([]record.PR, error) {
	prs := []record.PR{} // saved as [], not null, when nothing merged
	variables := map[string]string{"q": searchString(repo, merged)}
	for {
		out, err := c.post(searchQuery, variables)
		if err != nil {
			return nil, err
		}
		if len(out.Errors) > 0 || out.Data.Search == nil {
			return nil, fmt.Errorf("GitHub returned errors: %s", out.errorText())
		}
		search := out.Data.Search
		if search.IssueCount > searchLimit {
			return c.halves(repo, start, end)
		}
		for _, n := range search.Nodes {
			if n == nil || n.Number == 0 {
				continue
			}
			prs = append(prs, n.record())
		}
		if !search.PageInfo.HasNextPage {
			return prs, nil
		}
		variables["after"] = search.PageInfo.EndCursor
	}
}

func (c *client) halves(repo string, start, end time.Time) ([]record.PR, error) {
	if !start.Before(end) {
		return nil, fmt.Errorf("more than %d PRs merged in one second at %s", searchLimit, start.Format(time.RFC3339))
	}
	middle := start.Add((end.Sub(start) + time.Second) / 2).Truncate(time.Second)
	all := []record.PR{}
	for _, half := range [][2]time.Time{{start, middle.Add(-time.Second)}, {middle, end}} {
		merged := half[0].Format(time.RFC3339) + ".." + half[1].Format(time.RFC3339)
		prs, err := c.slice(repo, merged, half[0], half[1])
		if err != nil {
			return nil, err
		}
		all = append(all, prs...)
	}
	return all, nil
}
