// Package judge calls each pair a revert or a blame from what B says about A.
package judge

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"review-backtest/internal/record"
)

// ws and nonSpace are Python's Unicode \s and \S, so a non-breaking space matches as in the spike.
// Go's \b stays ASCII-only, unlike Python's; it differs only next to non-ASCII letters.
const (
	ws       = `[\s\p{Z}\x{1c}-\x{1f}\x{85}]`
	nonSpace = `[^\s\p{Z}\x{1c}-\x{1f}\x{85}]`
)

var (
	revertTitle = regexp.MustCompile(spaces(`(?i)^\s*(\w+(\([^)]*\))?!?:\s*)?revert\b`))
	blame       = regexp.MustCompile(spaces(`(?i)\b(revert(s|ed|ing)?|undo(es|ne|ing)?|roll(s|ed)?\s*back|back(s|ed)?\s*out|regress(ion|ed|es)?|` +
		`broke(n)?|break(s|ing)?|introduced|caused|fail(s|ed|ing)?\s+(on|since|after)|since\s+\S*#N\b|` +
		`bug\s+(in|from)|didn'?t\s+(quite\s+)?like|fix(es|ed)?\s+(a\s+|the\s+)?(bug|regression|issue|problem)s?\s+(in|from|introduced))`))
	neutral = regexp.MustCompile(spaces(`(?i)\b(follow[- ]?up\s+(to|on|for|of)|stacked\s+on|builds?\s+on|part\s+of|split\s+(out\s+)?from|depends\s+on|continu(es|ation\s+of))\b`))
	// strong are the words that keep a neutral sentence from being skipped.
	strong = regexp.MustCompile(`(?i)\b(revert|regress|broke|undo)`)
)

// spaces swaps the spike's \s and \S for their Unicode forms.
func spaces(pattern string) string {
	// \s first: nonSpace itself holds a \s that must stay.
	pattern = strings.ReplaceAll(pattern, `\s`, ws)
	return strings.ReplaceAll(pattern, `\S`, nonSpace)
}

// Run reads dir/pairs.jsonl and writes dir/answers.jsonl.
func Run(dir string) error {
	in, err := os.Open(filepath.Join(dir, "pairs.jsonl"))
	if err != nil {
		return err
	}
	defer in.Close()
	var pairs []record.Pair
	dec := json.NewDecoder(bufio.NewReader(in))
	for {
		var p record.Pair
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return fmt.Errorf("pairs.jsonl: %w", err)
		}
		pairs = append(pairs, p)
	}
	// Write beside the target and rename, so a failed run never leaves a cut-off answers.jsonl.
	out, err := os.CreateTemp(dir, "answers-*.tmp")
	if err != nil {
		return err
	}
	tmp := out.Name()
	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, a := range Judge(pairs) {
		if err := enc.Encode(a); err != nil {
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
	if err := os.Rename(tmp, filepath.Join(dir, "answers.jsonl")); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Judge gives every pair one answer from each detector, in pair order, revert before rule.
func Judge(pairs []record.Pair) []record.Answer {
	var out []record.Answer
	for _, p := range pairs {
		out = append(out,
			record.Answer{Pair: p.Pair, Judge: "revert", Score: flag(isRevert(p))},
			record.Answer{Pair: p.Pair, Judge: "rule", Score: flag(isBlame(p))},
		)
	}
	return out
}

func flag(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// isRevert: B's title is a revert and a sentence names A.
func isRevert(p record.Pair) bool {
	if !revertTitle.MatchString(p.BTitle) {
		return false
	}
	ref := refA(p.A)
	for _, s := range p.Sentences {
		if ref.MatchString(s) {
			return true
		}
	}
	return false
}

// refA matches A written as #A or /pull/A.
func refA(a int) *regexp.Regexp {
	n := strconv.Itoa(a)
	return regexp.MustCompile(`#` + n + `\b|/pull/` + n + `\b`)
}

// isBlame: some sentence naming A blames it. A neutral sentence ("follow-up to #N") is skipped
// unless it also says revert, regress, broke or undo.
func isBlame(p record.Pair) bool {
	ref := refA(p.A)
	for _, s := range p.Sentences {
		marked := ref.ReplaceAllString(s, "#N")
		if neutral.MatchString(marked) && !strong.MatchString(marked) {
			continue
		}
		if blame.MatchString(marked) {
			return true
		}
	}
	return false
}
