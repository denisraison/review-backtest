// Package mentions finds pairs of merged PRs where a later one names an earlier one.
package mentions

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"review-backtest/internal/record"
)

const (
	windowDays   = 14
	maxABody     = 1500 // characters
	maxBBody     = 3000
	mergeQueuePR = "trunk-merge/"
)

var (
	hashRef = regexp.MustCompile(`#(\d+)\b`)
	pullRef = regexp.MustCompile(`/pull/(\d+)\b`)
	pullURL = regexp.MustCompile(`/pull/\d+$`)
	// repoBefore matches the "github.com/owner/repo" that ends the text before a /pull/N.
	repoBefore = regexp.MustCompile(`(?i)github\.com/[^/\s]+/[^/\s]+$`)
	// shortBefore matches the "owner/repo" that ends the text before a #N (GitHub's cross-repository shorthand).
	shortBefore = regexp.MustCompile(`[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
)

// Run reads dir/prs/*.json and writes dir/pairs.jsonl.
func Run(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "prs", "*.json"))
	if err != nil {
		return err
	}
	var prs []record.PR
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var day []record.PR
		if err := json.Unmarshal(raw, &day); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		prs = append(prs, day...)
	}
	// Write beside the target and rename, so a failed run never leaves a cut-off pairs.jsonl.
	out, err := os.CreateTemp(dir, "pairs-*.tmp")
	if err != nil {
		return err
	}
	tmp := out.Name()
	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, p := range Pairs(prs) {
		if err := enc.Encode(p); err != nil {
			out.Close()
			os.Remove(tmp)
			return err
		}
	}
	if err := w.Flush(); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, "pairs.jsonl")); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Pairs returns every (A, later B) where B merged after A and within 14 days of it,
// and B's title or body names A as #A or a /pull/A link in B's own repository.
func Pairs(prs []record.PR) []record.Pair {
	byNumber := make(map[int]record.PR, len(prs))
	for _, p := range prs {
		byNumber[p.Number] = p
	}
	bs := slices.SortedFunc(slices.Values(prs), func(x, y record.PR) int {
		if c := x.MergedAt.Compare(y.MergedAt); c != 0 {
			return c
		}
		return x.Number - y.Number
	})
	var pairs []record.Pair
	for _, b := range bs {
		if strings.HasPrefix(b.Title, mergeQueuePR) {
			continue
		}
		text := b.Title + "\n" + b.Body
		sents := append(SplitSentences(b.Title), SplitSentences(b.Body)...)
		for _, n := range named(text, repoPath(b.URL)) {
			a, ok := byNumber[n]
			if !ok || n == b.Number || strings.HasPrefix(a.Title, mergeQueuePR) {
				continue
			}
			gap := b.MergedAt.Sub(a.MergedAt)
			if gap <= 0 || gap > windowDays*24*time.Hour {
				continue
			}
			pairs = append(pairs, record.Pair{
				Pair: fmt.Sprintf("%d-%d", a.Number, b.Number), A: a.Number, B: b.Number,
				ATitle: a.Title, ABody: cut(a.Body, maxABody),
				BTitle: b.Title, BBody: cut(b.Body, maxBBody),
				Sentences: mentioning(sents, n, repoPath(b.URL)),
			})
		}
	}
	return pairs
}

// repoPath is "github.com/owner/repo" from a PR URL, or "" when the URL is missing.
func repoPath(url string) string {
	url = strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	return strings.ToLower(pullURL.ReplaceAllString(url, ""))
}

// otherRepo is true when a /pull/N link is written with another repository's path.
func otherRepo(before, repo string) bool {
	m := repoBefore.FindString(before)
	return m != "" && repo != "" && strings.ToLower(m) != repo
}

// otherShorthand is true when a #N is written as owner/repo#N for another repository.
func otherShorthand(before, repo string) bool {
	m := shortBefore.FindString(before)
	return m != "" && repo != "" && "github.com/"+strings.ToLower(m) != repo
}

// refs lists the PR numbers a piece of text names, in order of first appearance.
func refs(text, repo string) []int {
	type hit struct{ at, n int }
	var hits []hit
	add := func(re *regexp.Regexp, skip func(before, repo string) bool) {
		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
			if skip(text[:m[0]], repo) {
				continue
			}
			n, err := strconv.Atoi(text[m[2]:m[3]])
			if err != nil {
				continue
			}
			hits = append(hits, hit{m[0], n})
		}
	}
	add(hashRef, otherShorthand)
	add(pullRef, otherRepo)
	slices.SortFunc(hits, func(x, y hit) int { return x.at - y.at })
	var out []int
	for _, h := range hits {
		if !slices.Contains(out, h.n) {
			out = append(out, h.n)
		}
	}
	return out
}

func named(text, repo string) []int { return refs(text, repo) }

func mentioning(sents []string, n int, repo string) []string {
	out := []string{}
	for _, s := range sents {
		if slices.Contains(refs(s, repo), n) {
			out = append(out, s)
		}
	}
	return out
}

// SplitSentences cuts text after ".", "!", "?" or a newline that is followed by whitespace,
// the same cuts as the spike's (?<=[.!?\n])\s+. The whitespace itself is dropped.
func SplitSentences(text string) []string {
	var out []string
	start := 0
	for i := 0; i < len(text); i++ {
		if !strings.ContainsRune(".!?\n", rune(text[i])) {
			continue
		}
		j := i + 1
		for j < len(text) && isSpace(text[j]) {
			j++
		}
		if j == i+1 {
			continue
		}
		out = append(out, text[start:i+1])
		start, i = j, j-1
	}
	return append(out, text[start:])
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func cut(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
