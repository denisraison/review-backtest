package mentions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"review-backtest/internal/record"
)

var base = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

func pr(number int, daysAfter float64, title, body string) record.PR {
	return record.PR{
		Number: number, Title: title, Body: body,
		URL:      fmt.Sprintf("https://github.com/o/r/pull/%d", number),
		MergedAt: base.Add(time.Duration(daysAfter * 24 * float64(time.Hour))),
	}
}

func names(pairs []record.Pair) []string {
	var out []string
	for _, p := range pairs {
		out = append(out, p.Pair)
	}
	return out
}

func TestPairWithinFourteenDays(t *testing.T) {
	a := pr(100, 0, "add x", "")
	for _, c := range []struct {
		days float64
		want int
	}{{13, 1}, {15, 0}} {
		b := pr(200, c.days, "fix y", "Broke since #100.")
		got := Pairs([]record.PR{a, b})
		if len(got) != c.want {
			t.Fatalf("%v days after: got %v pairs, want %d", c.days, names(got), c.want)
		}
		if c.want == 1 {
			p := got[0]
			if p.Pair != "100-200" || p.A != 100 || p.B != 200 || len(p.Sentences) != 1 || p.Sentences[0] != "Broke since #100." {
				t.Fatalf("unexpected pair %+v", p)
			}
		}
	}
}

func TestMergeQueuePRIsDropped(t *testing.T) {
	a := pr(100, 0, "add x", "")
	b := pr(200, 1, "trunk-merge/pr-100", "Merges #100.")
	if got := Pairs([]record.PR{a, b}); len(got) != 0 {
		t.Fatalf("got %v", names(got))
	}
}

func TestOnePairPerNamedPR(t *testing.T) {
	a1, a2 := pr(100, 0, "one", ""), pr(101, 0.5, "two", "")
	b := pr(200, 1, "revert", "Reverts #100 and /pull/101 too.")
	got := names(Pairs([]record.PR{b, a2, a1}))
	if strings.Join(got, ",") != "100-200,101-200" {
		t.Fatalf("got %v", got)
	}
}

func TestMentionNeedsWholeNumberAndOnlyLaterPRs(t *testing.T) {
	a := pr(10, 0, "a", "")
	earlier := pr(5, -1, "e", "see #10")
	other := pr(200, 1, "x", "mentions #100 and https://github.com/x/y/pull/10")
	if got := Pairs([]record.PR{a, earlier, other}); len(got) != 0 {
		t.Fatalf("got %v", names(got))
	}
}

func TestOtherRepositoryShorthandIsNotAMention(t *testing.T) {
	a := pr(100, 0, "add x", "")
	other := pr(200, 1, "x", "Needs x/y#100 first.")
	same := pr(201, 1, "y", "Needs o/r#100 first.")
	if got := names(Pairs([]record.PR{a, other, same})); strings.Join(got, ",") != "100-201" {
		t.Fatalf("got %v", got)
	}
}

func TestMergeQueuePRIsNotAnA(t *testing.T) {
	a := pr(100, 0, "trunk-merge/pr-99", "")
	b := pr(200, 1, "fix y", "Broke since #100.")
	if got := Pairs([]record.PR{a, b}); len(got) != 0 {
		t.Fatalf("got %v", names(got))
	}
}

func TestRunWritesPairsJSONL(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "prs"), 0o755); err != nil {
		t.Fatal(err)
	}
	day := `[{"number":100,"merged_at":"2026-11-01T12:00:00Z","title":"a","body":"AAA"},
	{"number":200,"merged_at":"2026-11-02T12:00:00Z","title":"b","body":"Reverts #100."}]`
	if err := os.WriteFile(filepath.Join(dir, "prs", "2026-11-01.json"), []byte(day), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Run(dir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "pairs.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"pair":"100-200","a":100,"b":200,"a_title":"a","a_body":"AAA","b_title":"b","b_body":"Reverts #100.","sentences":["Reverts #100."]}` + "\n"
	if string(raw) != want {
		t.Fatalf("got %s", raw)
	}
}
