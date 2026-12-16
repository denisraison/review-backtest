package judge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"review-backtest/internal/mentions"
	"review-backtest/internal/record"
)

func pair(bTitle string, sentences ...string) record.Pair {
	return record.Pair{Pair: "100-200", A: 100, B: 200, BTitle: bTitle, Sentences: sentences}
}

func score(t *testing.T, p record.Pair, judge string) float64 {
	t.Helper()
	var got []float64
	for _, a := range Judge([]record.Pair{p}) {
		if a.Pair != p.Pair {
			t.Fatalf("answer for pair %q, want %q", a.Pair, p.Pair)
		}
		if a.Judge == judge {
			got = append(got, a.Score)
		}
	}
	if len(got) != 1 {
		t.Fatalf("%d %s answers, want 1", len(got), judge)
	}
	return got[0]
}

func TestRevertTitleNamingA(t *testing.T) {
	p := pair("Revert \"add x\"", "This reverts #100.")
	if got := score(t, p, "revert"); got != 1 {
		t.Fatalf("revert score %v, want 1", got)
	}
}

func TestFollowUpScoresRuleZero(t *testing.T) {
	p := pair("add y", "Follow-up to #100.")
	if got := score(t, p, "rule"); got != 0 {
		t.Fatalf("rule score %v, want 0", got)
	}
	if got := score(t, p, "revert"); got != 0 {
		t.Fatalf("revert score %v, want 0", got)
	}
}

func TestBrokeSinceScoresRuleOne(t *testing.T) {
	p := pair("fix y", "Broke since #100.")
	if got := score(t, p, "rule"); got != 1 {
		t.Fatalf("rule score %v, want 1", got)
	}
}

func TestRevertNeedsTitleAndSentence(t *testing.T) {
	for name, p := range map[string]record.Pair{
		"title not revert":  pair("fix y", "Reverts #100."),
		"no sentence":       pair("Revert x"),
		"sentence not A":    pair("Revert x", "Reverts #1000."),
		"revert as a word":  pair("Reverting the cache", "Reverts #100."),
		"prefix then title": pair("  fix(api)!: revert x", "Reverts #100."),
	} {
		want := 0.0
		if name == "prefix then title" {
			want = 1
		}
		if got := score(t, p, "revert"); got != want {
			t.Errorf("%s: revert %v, want %v", name, got, want)
		}
	}
}

func TestNeutralWithBlameWordStillBlames(t *testing.T) {
	// "builds on" is neutral, but "broke" overrides it.
	if got := score(t, pair("x", "Builds on #100, which broke login."), "rule"); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
	// "introduced" is blame, but a neutral sentence with none of revert/regress/broke/undo is skipped.
	if got := score(t, pair("x", "Follow-up to #100 which introduced the cache."), "rule"); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestNonBreakingSpaceIsASpace(t *testing.T) {
	if got := score(t, pair("x", "Broke\u00a0since #100."), "rule"); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
	if got := score(t, pair("x", "Fails\u00a0since https://github.com/o/r/pull/100."), "rule"); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestOtherNumberIsNotMarked(t *testing.T) {
	// "since #N" only matches the named PR, the other number stays a plain #1000.
	if got := score(t, pair("x", "Since #1000 we cache it."), "rule"); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
	if got := score(t, pair("x", "Fails since https://github.com/o/r/pull/100."), "rule"); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
	if got := score(t, pair("x", "It's a bug in #100"), "rule"); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

// The sentence split must give the spike's results: (?<=[.!?\n])\s+.
func TestSentenceSplitMatchesSpike(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Fixes it. Broke since #100! Why? ok", []string{"Fixes it.", "Broke since #100!", "Why?", "ok"}},
		{"line one\nline two", []string{"line one\nline two"}},
		{"a\n\nb", []string{"a\n", "b"}},
		{"a.b is not a cut. v1.2 either", []string{"a.b is not a cut.", "v1.2 either"}},
		{"trailing.", []string{"trailing."}},
		{"", []string{""}},
		{"x.\n\n  y", []string{"x.", "y"}},
	} {
		got := mentions.SplitSentences(c.text)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

func TestRunWritesAnswersJSONL(t *testing.T) {
	dir := t.TempDir()
	line, _ := json.Marshal(pair("Revert x", "Reverts #100."))
	if err := os.WriteFile(filepath.Join(dir, "pairs.jsonl"), append(line, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Run(dir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "answers.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"pair":"100-200","judge":"revert","score":1}` + "\n" + `{"pair":"100-200","judge":"rule","score":1}` + "\n"
	if string(raw) != want {
		t.Fatalf("got %q, want %q", raw, want)
	}
}
