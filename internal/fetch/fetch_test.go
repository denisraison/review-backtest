package fetch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"review-backtest/internal/record"
)

func date(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func node(number int) string {
	return fmt.Sprintf(`{"number":%d,"createdAt":"2026-11-05T01:00:00Z","mergedAt":"2026-11-05T02:00:00Z","author":null,"mergeCommit":null,"commits":{"nodes":[{"commit":{"statusCheckRollup":null}}]}}`, number)
}

func searchPage(count, remaining int, next string, nodes ...string) string {
	return fmt.Sprintf(`{"data":{"rateLimit":{"cost":1,"remaining":%d},"search":{"issueCount":%d,"pageInfo":{"hasNextPage":%t,"endCursor":%q},"nodes":[%s]}}}`,
		remaining, count, next != "", next, strings.Join(nodes, ","))
}

// start serves answer for day searches and a readable repository otherwise, for a one-month run ending 2026-11-05.
func start(t *testing.T, answer func(w http.ResponseWriter, day, after string)) Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string
			Variables struct{ Q, After string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if strings.Contains(req.Query, "repository(") {
			io.WriteString(w, `{"data":{"rateLimit":{"cost":1,"remaining":4999},"repository":{"id":"R_1"},"search":{"issueCount":1}}}`)
			return
		}
		_, day, _ := strings.Cut(req.Variables.Q, "merged:")
		answer(w, day, req.Variables.After)
	}))
	t.Cleanup(srv.Close)
	return Config{
		URL: srv.URL, Token: "t", Repo: "o/r", Months: 1, AsOf: date("2026-11-05"),
		Dir: t.TempDir(), Progress: io.Discard,
		Sleep: func(time.Duration) { t.Error("unexpected sleep") },
	}
}

func savedNumbers(t *testing.T, cfg Config, day string) []int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(cfg.Dir, "prs", day+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var prs []record.PR
	if err := json.Unmarshal(raw, &prs); err != nil {
		t.Fatal(err)
	}
	var out []int
	for _, p := range prs {
		out = append(out, p.Number)
	}
	return out
}

func savedDay(t *testing.T, cfg Config, day string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(cfg.Dir, "prs", day+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// failing serves status to the first failures calls for 2026-11-05, then one PR.
// It returns how many calls that day got and how long the fetch slept between them.
func failing(t *testing.T, failures, status int, retryAfter string) (Config, *int, *[]time.Duration) {
	t.Helper()
	calls, slept := new(int), new([]time.Duration)
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		if day != "2026-11-05" {
			io.WriteString(w, searchPage(0, 4999, ""))
			return
		}
		*calls++
		if *calls > failures {
			io.WriteString(w, searchPage(1, 4999, "", node(1)))
			return
		}
		if retryAfter != "" {
			w.Header().Set("Retry-After", retryAfter)
		}
		http.Error(w, "try later", status)
	})
	cfg.Sleep = func(d time.Duration) { *slept = append(*slept, d) }
	return cfg, calls, slept
}

func TestGivenAPassingGitHubErrorWhenFetchedThenItWaitsAndTriesAgain(t *testing.T) {
	for _, c := range []struct {
		name       string
		status     int
		retryAfter string
		wait       time.Duration
	}{
		{"502", 502, "", 2 * time.Second},
		{"503", 503, "", 2 * time.Second},
		{"504", 504, "", 2 * time.Second},
		{"503 with retry-after", 503, "7", 7 * time.Second},
		{"secondary rate limit as 403", 403, "60", time.Minute},
		{"secondary rate limit as 429", 429, "60", time.Minute},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg, calls, slept := failing(t, 1, c.status, c.retryAfter)
			if err := Run(cfg); err != nil {
				t.Fatal(err)
			}
			if got := savedNumbers(t, cfg, "2026-11-05"); !slices.Equal(got, []int{1}) {
				t.Errorf("saved %v", got)
			}
			if *calls != 2 || !slices.Equal(*slept, []time.Duration{c.wait}) {
				t.Errorf("%d calls, slept %v", *calls, *slept)
			}
		})
	}
}

func TestGivenAGitHubErrorThatStaysWhenFetchedThenItGivesUpAfter4Attempts(t *testing.T) {
	cfg, calls, slept := failing(t, 100, 502, "")
	err := Run(cfg)
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("error %v", err)
	}
	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second}
	if *calls != 4 || !slices.Equal(*slept, want) {
		t.Errorf("%d calls, slept %v", *calls, *slept)
	}
}

func TestGivenAnErrorThatWillNotPassWhenFetchedThenItFailsAtOnce(t *testing.T) {
	// 403 and 429 are secondary rate limits only when GitHub sends retry-after.
	for _, status := range []int{401, 403, 429, 500} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			cfg, calls, slept := failing(t, 100, status, "")
			if err := Run(cfg); err == nil {
				t.Fatal("no error")
			}
			if *calls != 1 || len(*slept) != 0 {
				t.Errorf("%d calls, slept %v", *calls, *slept)
			}
		})
	}
}

func TestGivenADayWithNoMergesWhenFetchedThenItsFileIsAnEmptyList(t *testing.T) {
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		io.WriteString(w, searchPage(0, 4999, ""))
	})
	if err := Run(cfg); err != nil {
		t.Fatal(err)
	}
	if got := savedDay(t, cfg, "2026-11-05"); got != "[]" {
		t.Errorf("saved %s", got)
	}
}

func TestGivenAPRWithNoLabelsFilesReviewsOrReadyEventsWhenFetchedThenTheyAreEmptyLists(t *testing.T) {
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		if day != "2026-11-05" {
			io.WriteString(w, searchPage(0, 4999, ""))
			return
		}
		io.WriteString(w, searchPage(1, 4999, "", node(1)))
	})
	if err := Run(cfg); err != nil {
		t.Fatal(err)
	}
	got := savedDay(t, cfg, "2026-11-05")
	for _, want := range []string{`"labels":[]`, `"files":[]`, `"reviews":[]`, `"ready_events":[]`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
}

func TestGivenADayWithOver1000MergedPRsWhenFetchedThenItIsSplitIntoHalvesUntilEachFits(t *testing.T) {
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		switch day {
		case "2026-11-05":
			io.WriteString(w, searchPage(2500, 4999, "c", node(99)))
		case "2026-11-05T00:00:00Z..2026-11-05T11:59:59Z":
			io.WriteString(w, searchPage(1, 4999, "", node(1)))
		case "2026-11-05T12:00:00Z..2026-11-05T23:59:59Z":
			io.WriteString(w, searchPage(1500, 4999, "c", node(99)))
		case "2026-11-05T12:00:00Z..2026-11-05T17:59:59Z":
			io.WriteString(w, searchPage(1, 4999, "", node(2)))
		case "2026-11-05T18:00:00Z..2026-11-05T23:59:59Z":
			io.WriteString(w, searchPage(1, 4999, "", node(3)))
		default:
			io.WriteString(w, searchPage(0, 4999, ""))
		}
	})
	if err := Run(cfg); err != nil {
		t.Fatal(err)
	}
	if got := savedNumbers(t, cfg, "2026-11-05"); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("saved %v", got)
	}
}

func TestGivenAPRRepeatedAcrossPagesWhenFetchedThenItIsSavedOnce(t *testing.T) {
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		switch {
		case day == "2026-11-05" && after == "":
			io.WriteString(w, searchPage(2, 4999, "c", node(1), node(2)))
		case day == "2026-11-05":
			io.WriteString(w, searchPage(2, 4999, "", node(2)))
		default:
			io.WriteString(w, searchPage(0, 4999, ""))
		}
	})
	if err := Run(cfg); err != nil {
		t.Fatal(err)
	}
	if got := savedNumbers(t, cfg, "2026-11-05"); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("saved %v", got)
	}
}

func TestGivenFewerThan400CallsLeftWhenFetchingThenItSleepsUntilTheResetAndSaysSo(t *testing.T) {
	reset := time.Now().Add(10 * time.Minute)
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		remaining := 4999
		if day == "2026-10-05" {
			remaining = 399
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
		}
		io.WriteString(w, searchPage(0, remaining, ""))
	})
	var slept []time.Duration
	var progress bytes.Buffer
	cfg.Sleep = func(d time.Duration) { slept = append(slept, d) }
	cfg.Progress = &progress
	if err := Run(cfg); err != nil {
		t.Fatal(err)
	}
	if len(slept) != 1 || slept[0] < 9*time.Minute || slept[0] > 11*time.Minute {
		t.Errorf("slept %v", slept)
	}
	if !strings.Contains(progress.String(), "sleeping") {
		t.Errorf("progress %q", progress.String())
	}
}

func TestGivenAMonthEndAsOfWhenFetchedThenTheWindowStartsOnTheLastDayOfTheShorterMonth(t *testing.T) {
	cfg := start(t, func(w http.ResponseWriter, day, after string) {
		io.WriteString(w, searchPage(0, 4999, ""))
	})
	cfg.Months, cfg.AsOf = 6, date("2026-08-31")
	if err := Run(cfg); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(cfg.Dir, "prs", "*.json"))
	if len(files) == 0 || filepath.Base(files[0]) != "2026-02-28.json" {
		t.Errorf("first day file %v", files[:min(1, len(files))])
	}
}

func TestGivenAFailedPageWhenFetchingThenTheErrorNamesTheDayAndOnlyThatDayIsNotSaved(t *testing.T) {
	for name, fail := range map[string]func(http.ResponseWriter){
		"http status":    func(w http.ResponseWriter) { http.Error(w, "bad gateway", http.StatusBadGateway) },
		"graphql errors": func(w http.ResponseWriter) { io.WriteString(w, `{"errors":[{"message":"timeout"}]}`) },
		"not json":       func(w http.ResponseWriter) { io.WriteString(w, `<html>`) },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := start(t, func(w http.ResponseWriter, day, after string) {
				switch {
				case day != "2026-10-06":
					io.WriteString(w, searchPage(0, 4999, ""))
				case after == "":
					io.WriteString(w, searchPage(2, 4999, "c", node(1)))
				default:
					fail(w)
				}
			})
			cfg.Sleep = func(time.Duration) {} // the 502 is retried before the day fails
			err := Run(cfg)
			if err == nil || !strings.Contains(err.Error(), "2026-10-06") {
				t.Fatalf("error %v", err)
			}
			if got := savedDay(t, cfg, "2026-10-05"); got != "[]" {
				t.Errorf("earlier day %s", got)
			}
			if _, err := os.Stat(filepath.Join(cfg.Dir, "prs", "2026-10-06.json")); !os.IsNotExist(err) {
				t.Errorf("failed day was saved")
			}
		})
	}
}

func TestGivenGitHubRefusesTheFirstCallForAnotherReasonWhenFetchedThenItDoesNotSayTheRepoIsMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"errors":[{"type":"RATE_LIMITED","message":"API rate limit exceeded"}]}`)
	}))
	t.Cleanup(srv.Close)
	err := Run(Config{URL: srv.URL, Token: "t", Repo: "o/r", Months: 1, AsOf: date("2026-11-05"), Dir: t.TempDir(), Progress: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "API rate limit exceeded") || strings.Contains(err.Error(), "not found") {
		t.Errorf("error %v", err)
	}
}
