package fetch

import (
	"time"

	"review-backtest/internal/record"
)

// maxReviews is the query's review page size. The query has no "more reviews"
// flag, so a full page counts as truncated.
const maxReviews = 30

type login struct {
	Login    string `json:"login"`
	Typename string `json:"__typename"`
}

// searchNode is one pull request as GitHub sends it. Null objects decode to zero values.
type searchNode struct {
	Number       int       `json:"number"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	CreatedAt    time.Time `json:"createdAt"`
	MergedAt     time.Time `json:"mergedAt"`
	IsDraft      bool      `json:"isDraft"`
	Additions    int       `json:"additions"`
	Deletions    int       `json:"deletions"`
	ChangedFiles int       `json:"changedFiles"`
	HeadRefName  string    `json:"headRefName"`
	Body         string    `json:"body"`
	Author       login     `json:"author"`
	MergedBy     login     `json:"mergedBy"`
	Labels       struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"labels"`
	Files struct {
		PageInfo struct {
			HasNextPage bool `json:"hasNextPage"`
		} `json:"pageInfo"`
		Nodes []struct {
			Path string `json:"path"`
		} `json:"nodes"`
	} `json:"files"`
	Reviews struct {
		Nodes []struct {
			Author      login     `json:"author"`
			SubmittedAt time.Time `json:"submittedAt"`
			State       string    `json:"state"`
		} `json:"nodes"`
	} `json:"reviews"`
	Ready struct {
		Nodes []struct {
			Typename  string    `json:"__typename"`
			CreatedAt time.Time `json:"createdAt"`
		} `json:"nodes"`
	} `json:"ready"`
	Commits struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup struct {
					State string `json:"state"`
				} `json:"statusCheckRollup"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
	MergeCommit struct {
		MessageBody string `json:"messageBody"`
	} `json:"mergeCommit"`
}

func (n searchNode) record() record.PR {
	pr := record.PR{
		Number: n.Number, Title: n.Title, URL: n.URL, CreatedAt: n.CreatedAt, MergedAt: n.MergedAt,
		IsDraft: n.IsDraft, Additions: n.Additions, Deletions: n.Deletions, ChangedFiles: n.ChangedFiles,
		Branch: n.HeadRefName, Body: n.Body,
		Author:       record.Author{Login: n.Author.Login, Type: n.Author.Typename},
		MergedBy:     n.MergedBy.Login,
		MergeMessage: n.MergeCommit.MessageBody,
		Truncated:    n.Files.PageInfo.HasNextPage || len(n.Reviews.Nodes) >= maxReviews,
		// Empty lists are saved as [], not null.
		Labels:      make([]string, 0, len(n.Labels.Nodes)),
		Files:       make([]string, 0, len(n.Files.Nodes)),
		Reviews:     make([]record.Review, 0, len(n.Reviews.Nodes)),
		ReadyEvents: make([]record.ReadyEvent, 0, len(n.Ready.Nodes)),
	}
	for _, l := range n.Labels.Nodes {
		pr.Labels = append(pr.Labels, l.Name)
	}
	for _, f := range n.Files.Nodes {
		pr.Files = append(pr.Files, f.Path)
	}
	for _, r := range n.Reviews.Nodes {
		pr.Reviews = append(pr.Reviews, record.Review{Author: r.Author.Login, SubmittedAt: r.SubmittedAt, State: r.State})
	}
	for _, e := range n.Ready.Nodes {
		pr.ReadyEvents = append(pr.ReadyEvents, record.ReadyEvent{Type: e.Typename, CreatedAt: e.CreatedAt})
	}
	if len(n.Commits.Nodes) > 0 {
		pr.Checks = n.Commits.Nodes[0].Commit.StatusCheckRollup.State
	}
	return pr
}
