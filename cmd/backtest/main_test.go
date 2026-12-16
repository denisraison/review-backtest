package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"review-backtest/internal/record"
)

var today = time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)

// fakeGitHub serves the recorded GraphQL pages by their q and after variables.
type fakeGitHub struct {
	mu       sync.Mutex
	pages    map[[2]string]json.RawMessage
	searches []string // q of each day search asked for
	requests int
	noRepo   bool
	token    string // the only bearer token accepted
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	files, err := filepath.Glob("../../tests/fixtures/github/*/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	f := &fakeGitHub{pages: map[[2]string]json.RawMessage{}, token: "test-token"}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var p struct {
			Q, After string
			Response json.RawMessage
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			t.Fatal(err)
		}
		f.pages[[2]string{p.Q, p.After}] = p.Response
	}
	return f
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests++
	if r.Header.Get("Authorization") != "Bearer "+f.token {
		http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
		return
	}
	var req struct {
		Query     string
		Variables struct{ Q, After string }
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// The first request asks whether the repository is readable and how many PRs the window holds.
	if strings.Contains(req.Query, "repository(") {
		if f.noRepo {
			io.WriteString(w, `{"data":{"repository":null,"search":{"issueCount":0}},"errors":[{"type":"NOT_FOUND","message":"Could not resolve to a Repository"}]}`)
			return
		}
		io.WriteString(w, `{"data":{"rateLimit":{"cost":1,"remaining":4999},"repository":{"id":"R_1"},"search":{"issueCount":425}}}`)
		return
	}
	if req.Variables.After == "" {
		f.searches = append(f.searches, req.Variables.Q)
	}
	if page, ok := f.pages[[2]string{req.Variables.Q, req.Variables.After}]; ok {
		w.Write(page)
		return
	}
	if req.Variables.After != "" {
		http.Error(w, "no recorded page for this cursor", http.StatusNotFound)
		return
	}
	io.WriteString(w, `{"data":{"rateLimit":{"cost":1,"remaining":4999},"search":{"issueCount":0,"pageInfo":{"hasNextPage":false},"nodes":[]}}}`)
}

// setup starts the fake, moves into an empty folder and points the tool at the fake.
func setup(t *testing.T) *fakeGitHub {
	t.Helper()
	f := newFakeGitHub(t)
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	t.Chdir(t.TempDir())
	t.Setenv("BACKTEST_GITHUB_URL", srv.URL)
	t.Setenv("GITHUB_TOKEN", "test-token")
	return f
}

func backtest(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut, today)
	return code, out.String(), errOut.String()
}

func sentryArgs(extra ...string) []string {
	return append([]string{"run", "getsentry/sentry", "--months", "1", "--as-of", "2026-11-05"}, extra...)
}

const sentryDir = ".backtest/getsentry__sentry"

func readJSON[T any](t *testing.T, name string) T {
	t.Helper()
	var v T
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

func readDay(t *testing.T, dir, day string) []record.PR {
	t.Helper()
	return readJSON[[]record.PR](t, filepath.Join(dir, "prs", day+".json"))
}

func TestGivenTheSentryFixturesWhenRunThenOneFilePerMergeDayHoldsEveryPR(t *testing.T) {
	setup(t)
	code, stdout, stderr := backtest(sentryArgs()...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	files, _ := filepath.Glob(sentryDir + "/prs/*.json")
	if len(files) != 32 { // 2026-10-05 to 2026-11-05, both included
		t.Fatalf("%d day files, want 32", len(files))
	}
	for day, want := range map[string]int{"2026-10-05": 0, "2026-11-03": 141, "2026-11-04": 142, "2026-11-05": 142} {
		if got := len(readDay(t, sentryDir, day)); got != want {
			t.Errorf("%s: %d PRs, want %d", day, got, want)
		}
	}
	if !strings.Contains(stdout, "32 merge days") || !strings.Contains(stdout, "API calls") {
		t.Errorf("progress does not give merge days and API calls: %q", stdout)
	}
}

func TestGivenARecordedPRWhenFetchedThenTheSavedRecordKeepsItsFields(t *testing.T) {
	setup(t)
	if code, _, stderr := backtest(sentryArgs()...); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	prs := readDay(t, sentryDir, "2026-11-03")
	i := slices.IndexFunc(prs, func(p record.PR) bool { return p.Number == 129823 })
	if i < 0 {
		t.Fatal("PR 129823 missing")
	}
	p := prs[i]
	merged := time.Date(2026, 11, 3, 23, 16, 41, 0, time.UTC)
	if p.Title != "ref(autofix): Remove autofix-verify-pr-content flag" || !p.MergedAt.Equal(merged) ||
		p.Additions != 3 || p.Deletions != 12 || p.ChangedFiles != 4 || p.Truncated ||
		p.Branch != "nico/ref/remove-autofix-verify-pr-content" || p.Checks != "SUCCESS" ||
		p.Author != (record.Author{Login: "NicoHinderling", Type: "User"}) || p.MergedBy != "NicoHinderling" {
		t.Errorf("wrong record: %+v", p)
	}
	if !slices.Equal(p.Labels, []string{"Scope: Backend"}) || len(p.Files) != 4 || p.Files[0] != "src/sentry/features/temporary.py" {
		t.Errorf("labels %v files %v", p.Labels, p.Files)
	}
	if len(p.Reviews) != 1 || p.Reviews[0].Author != "Zylphrex" || p.Reviews[0].State != "APPROVED" || p.Reviews[0].SubmittedAt.IsZero() {
		t.Errorf("reviews %+v", p.Reviews)
	}
	if !strings.Contains(p.Body, "autofix-verify-pr-content") || !strings.Contains(p.MergeMessage, "Behavior is unchanged") {
		t.Errorf("body or merge message lost")
	}
}

func TestGivenPRsWithMoreThan100FilesOr30ReviewsWhenFetchedThenTheyAreFlaggedTruncated(t *testing.T) {
	setup(t)
	for _, c := range []struct {
		repo, dir, asOf string
		days            []string
		want            int
	}{
		{"getsentry/sentry", sentryDir, "2026-11-05", []string{"2026-11-03", "2026-11-04", "2026-11-05"}, 4},
		{"PostHog/posthog", ".backtest/PostHog__posthog", "2026-11-18", []string{"2026-11-18"}, 10},
	} {
		if code, _, stderr := backtest("run", c.repo, "--months", "1", "--as-of", c.asOf); code != 0 {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		got := 0
		for _, day := range c.days {
			for _, p := range readDay(t, c.dir, day) {
				if p.Truncated {
					got++
				}
			}
		}
		if got != c.want {
			t.Errorf("%s: %d truncated, want %d", c.repo, got, c.want)
		}
	}
}

func TestGivenARunWhenItSavesRunJSONThenItRecordsTheSettings(t *testing.T) {
	setup(t)
	if code, _, stderr := backtest(sentryArgs()...); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	got := readJSON[map[string]any](t, sentryDir+"/run.json")
	want := map[string]any{"repo": "getsentry/sentry", "months": 1.0, "as_of": "2026-11-05", "window_days": 14.0, "yes": 0.7, "no": 0.3, "version": version}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("run.json has other keys: %v", got)
	}
}

func TestGivenSavedDaysWhenRunAgainThenOnlyTheAsOfDayIsRefetched(t *testing.T) {
	f := setup(t)
	if code, _, stderr := backtest(sentryArgs()...); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	f.searches = nil
	code, stdout, stderr := backtest(sentryArgs()...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	want := []string{"repo:getsentry/sentry is:pr is:merged merged:2026-11-05"}
	if !slices.Equal(f.searches, want) {
		t.Errorf("searched %v, want %v", f.searches, want)
	}
	if !strings.Contains(stdout, "31 saved") {
		t.Errorf("progress does not say days were reused: %q", stdout)
	}
}

func TestGivenASavedRunWhenAsOfOrMonthsDifferThenItExits1AndSaysToDeleteTheFolder(t *testing.T) {
	for name, args := range map[string][]string{
		"as-of":  {"run", "getsentry/sentry", "--months", "1", "--as-of", "2026-11-04"},
		"months": {"run", "getsentry/sentry", "--months", "2", "--as-of", "2026-11-05"},
	} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			if code, _, stderr := backtest(sentryArgs()...); code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			before := f.requests
			code, _, stderr := backtest(args...)
			if code != 1 || !strings.Contains(stderr, "fetch:") || !strings.Contains(stderr, "delete "+sentryDir) {
				t.Errorf("exit %d, stderr %q", code, stderr)
			}
			if f.requests != before {
				t.Errorf("GitHub was called")
			}
		})
	}
}

func TestGivenNoTokenAndNoGhWhenRunThenItExits1AndSaysHowToLogIn(t *testing.T) {
	f := setup(t)
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("PATH", t.TempDir())
	code, _, stderr := backtest(sentryArgs()...)
	if code != 1 || !strings.Contains(stderr, "GITHUB_TOKEN") || !strings.Contains(stderr, "gh auth login") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if f.requests != 0 {
		t.Errorf("GitHub was called")
	}
}

func TestGivenOnlyAGhLoginWhenRunThenItUsesTheGhToken(t *testing.T) {
	f := setup(t)
	f.token = "from-gh"
	bin := t.TempDir()
	script := "#!/bin/sh\n[ \"$1 $2\" = \"auth token\" ] && echo from-gh\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("PATH", bin)
	if code, _, stderr := backtest(sentryArgs()...); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
}

func TestGivenBadArgumentsWhenRunThenItExits2(t *testing.T) {
	f := setup(t)
	for _, args := range [][]string{
		{},
		{"walk", "a/b"},
		{"run"},
		{"run", "sentry"},
		{"run", "a/b/c"},
		{"run", "a/.."},
		{"run", "a/b", "c/d"},
		{"run", "a/b", "--months", "0"},
		{"run", "a/b", "--months", "25"},
		{"run", "a/b", "--months", "six"},
		{"run", "a/b", "--as-of", "2026-13-01"},
		{"run", "a/b", "--as-of", "2026-12-15"}, // after today
		{"run", "a/b", "--colour"},
	} {
		code, _, stderr := backtest(args...)
		if code != 2 || !strings.Contains(stderr, "usage: backtest run owner/repo") {
			t.Errorf("%q: exit %d, stderr %q", args, code, stderr)
		}
	}
	if f.requests != 0 {
		t.Errorf("GitHub was called")
	}
}

func TestGivenNoAsOfOrMonthsWhenRunThenTheWindowIsTheSixMonthsUpToTodayUTC(t *testing.T) {
	setup(t)
	if code, _, stderr := backtest("run", "getsentry/sentry"); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	got := readJSON[record.Run](t, sentryDir+"/run.json")
	if got.Months != 6 || got.AsOf != "2026-12-14" {
		t.Errorf("months %d as-of %s", got.Months, got.AsOf)
	}
	for _, day := range []string{"2026-06-14", "2026-12-14"} {
		readDay(t, sentryDir, day)
	}
}

func TestGivenARepoThatCannotBeReadWhenRunThenItExits1AndLeavesNoFolder(t *testing.T) {
	f := setup(t)
	f.noRepo = true
	code, _, stderr := backtest(sentryArgs()...)
	if code != 1 || !strings.Contains(stderr, "fetch:") || !strings.Contains(stderr, "getsentry/sentry not found or not readable") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if _, err := os.Stat(sentryDir); !os.IsNotExist(err) {
		t.Errorf("%s was created", sentryDir)
	}
}

func TestGivenTheSentryFixturesWhenRunThenAnswersHoldARevertAndARuleLinePerPair(t *testing.T) {
	setup(t)
	if code, _, stderr := backtest(sentryArgs()...); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	pairs, err := os.ReadFile(filepath.Join(sentryDir, "pairs.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	answers, err := os.ReadFile(filepath.Join(sentryDir, "answers.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	np, na := strings.Count(string(pairs), "\n"), strings.Count(string(answers), "\n")
	if np == 0 || na != 2*np {
		t.Fatalf("%d pairs, %d answers, want two answers per pair", np, na)
	}
}
