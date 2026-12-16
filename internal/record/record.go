// Package record holds the plain structs the stages pass to each other as files.
package record

import "time"

// Run is run.json: the settings one output folder was built with.
type Run struct {
	Repo       string  `json:"repo"`
	Months     int     `json:"months"`
	AsOf       string  `json:"as_of"`
	WindowDays int     `json:"window_days"`
	Yes        float64 `json:"yes"`
	No         float64 `json:"no"`
	Version    string  `json:"version"`
}

// PR is one merged pull request. A file prs/YYYY-MM-DD.json is a JSON array of these.
type PR struct {
	Number       int       `json:"number"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	CreatedAt    time.Time `json:"created_at"`
	MergedAt     time.Time `json:"merged_at"`
	IsDraft      bool      `json:"is_draft"`
	Additions    int       `json:"additions"`
	Deletions    int       `json:"deletions"`
	ChangedFiles int       `json:"changed_files"`
	Branch       string    `json:"branch"`
	Body         string    `json:"body"`
	// Author is empty when GitHub no longer has the account.
	Author      Author       `json:"author"`
	MergedBy    string       `json:"merged_by"`
	Labels      []string     `json:"labels"`
	Files       []string     `json:"files"`
	Reviews     []Review     `json:"reviews"`
	ReadyEvents []ReadyEvent `json:"ready_events"`
	// Checks is the last commit's statusCheckRollup state, empty when it has none.
	Checks       string `json:"checks"`
	MergeMessage string `json:"merge_message"`
	// Truncated means the file or review list may be incomplete.
	Truncated bool `json:"truncated"`
}

type Author struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type Review struct {
	Author      string    `json:"author"`
	SubmittedAt time.Time `json:"submitted_at"`
	State       string    `json:"state"`
}

// ReadyEvent is a ReadyForReviewEvent or ConvertToDraftEvent.
type ReadyEvent struct {
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

// Pair is one line of pairs.jsonl: a later PR B that names an earlier PR A. It is everything a judge may see.
type Pair struct {
	Pair      string   `json:"pair"`
	A         int      `json:"a"`
	B         int      `json:"b"`
	ATitle    string   `json:"a_title"`
	ABody     string   `json:"a_body"`
	BTitle    string   `json:"b_title"`
	BBody     string   `json:"b_body"`
	Sentences []string `json:"sentences"`
}

// Answer is one line of answers.jsonl: one detector's 0 or 1 call on one pair.
type Answer struct {
	Pair  string  `json:"pair"`
	Judge string  `json:"judge"`
	Score float64 `json:"score"`
}
