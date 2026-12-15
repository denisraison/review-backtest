// Package fetch saves a repository's merged pull requests, one file per merge day.
package fetch

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"review-backtest/internal/record"
)

type Config struct {
	URL      string // GraphQL endpoint
	Token    string
	Repo     string // owner/name
	Months   int
	AsOf     time.Time // midnight UTC
	Version  string
	Dir      string // the repo's output folder
	Progress io.Writer
	Sleep    func(time.Duration)
}

// The judge stage's settings, recorded in run.json so a later run with other settings
// is refused instead of mixing results (spec, Part 1, fetch).
const (
	judgeWindowDays = 14
	judgeYes        = 0.7
	judgeNo         = 0.3
)

// Run writes run.json and prs/YYYY-MM-DD.json into cfg.Dir. A saved day is kept,
// except the as-of day, which may have been partial.
func Run(cfg Config) error {
	settings := record.Run{
		Repo: cfg.Repo, Months: cfg.Months, AsOf: cfg.AsOf.Format(time.DateOnly),
		WindowDays: judgeWindowDays, Yes: judgeYes, No: judgeNo, Version: cfg.Version,
	}
	runFile := filepath.Join(cfg.Dir, "run.json")
	if err := checkSaved(runFile, settings, cfg.Dir); err != nil {
		return err
	}

	days := mergeDays(cfg.AsOf, cfg.Months)
	var todo []string
	for _, day := range days {
		_, err := os.Stat(dayFile(cfg.Dir, day))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err != nil || day == settings.AsOf {
			todo = append(todo, day)
		}
	}

	gh := &client{url: cfg.URL, token: cfg.Token, progress: cfg.Progress, sleep: cfg.Sleep}
	total, err := gh.preflight(cfg.Repo, days[0]+".."+days[len(days)-1])
	if err != nil {
		return err
	}
	// At least one call per day, more where a day holds more than one page.
	calls := max(len(todo), (total*len(todo)/len(days)+pageSize-1)/pageSize)
	fmt.Fprintf(cfg.Progress, "fetch: %d merge days (%d saved, %d to fetch), about %d API calls\n",
		len(days), len(days)-len(todo), len(todo), calls)

	if err := os.MkdirAll(filepath.Join(cfg.Dir, "prs"), 0o755); err != nil {
		return err
	}
	if err := writeJSON(runFile, settings); err != nil {
		return err
	}
	fetched := 0
	for _, day := range todo {
		start, err := time.Parse(time.DateOnly, day)
		if err != nil {
			return err
		}
		prs, err := gh.slice(cfg.Repo, day, start, start.Add(24*time.Hour-time.Second))
		if err != nil {
			return fmt.Errorf("day %s: %w", day, err)
		}
		prs = sortUnique(prs)
		if err := writeJSON(dayFile(cfg.Dir, day), prs); err != nil {
			return err
		}
		fetched += len(prs)
	}
	fmt.Fprintf(cfg.Progress, "fetch: saved %d merged PRs for %d days\n", fetched, len(todo))
	return nil
}

func checkSaved(runFile string, want record.Run, dir string) error {
	raw, err := os.ReadFile(runFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved record.Run
	if err := json.Unmarshal(raw, &saved); err != nil {
		return fmt.Errorf("%s does not parse, delete %s and run again: %w", runFile, dir, err)
	}
	if saved.Months != want.Months || saved.AsOf != want.AsOf {
		return fmt.Errorf("%s was built with --months %d --as-of %s, not --months %d --as-of %s: delete %s to start over, or pass the saved values",
			dir, saved.Months, saved.AsOf, want.Months, want.AsOf, dir)
	}
	return nil
}

// mergeDays lists every day from asOf minus months calendar months up to asOf.
func mergeDays(asOf time.Time, months int) []string {
	y, m, d := asOf.Date()
	first := time.Date(y, m-time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	// AddDate would roll 31 February over into March; stop at the month's last day instead.
	lastDay := first.AddDate(0, 1, -1).Day()
	var days []string
	for day := first.AddDate(0, 0, min(d, lastDay)-1); !day.After(asOf); day = day.AddDate(0, 0, 1) {
		days = append(days, day.Format(time.DateOnly))
	}
	return days
}

func dayFile(dir, day string) string { return filepath.Join(dir, "prs", day+".json") }

func sortUnique(prs []record.PR) []record.PR {
	slices.SortFunc(prs, func(a, b record.PR) int { return a.Number - b.Number })
	return slices.CompactFunc(prs, func(a, b record.PR) bool { return a.Number == b.Number })
}

// writeJSON replaces name in one step, so a saved day is never half written.
func writeJSON(name string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.WriteFile(name+".tmp", raw, 0o644); err != nil {
		return err
	}
	return os.Rename(name+".tmp", name)
}
