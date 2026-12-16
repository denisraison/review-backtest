// Command backtest shows from a repository's own merged PRs how safe skipping review would have been.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"review-backtest/internal/fetch"
	"review-backtest/internal/judge"
	"review-backtest/internal/mentions"
)

const usage = "usage: backtest run owner/repo [--months 6] [--as-of YYYY-MM-DD]"

// maxMonths keeps a mistyped --months from fetching years of days.
const maxMonths = 24

// version is set at release with -ldflags "-X main.version=...".
var version = "dev"

var repoName = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

type arguments struct {
	repo   string
	months int
	asOf   time.Time
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now())) }

// run returns the exit code: 0 done, 1 a stage failed, 2 bad arguments.
func run(args []string, stdout, stderr io.Writer, now time.Time) int {
	a, err := parseArguments(args, now)
	if err != nil {
		fmt.Fprintf(stderr, "backtest: %v\n%s\n", err, usage)
		return 2
	}
	if err := runFetch(a, stdout); err != nil {
		fmt.Fprintf(stderr, "backtest: fetch: %v\n", err)
		return 1
	}
	if err := runMentions(a, stdout); err != nil {
		fmt.Fprintf(stderr, "backtest: mentions: %v\n", err)
		return 1
	}
	if err := runJudge(a, stdout); err != nil {
		fmt.Fprintf(stderr, "backtest: judge: %v\n", err)
		return 1
	}
	return 0
}

func parseArguments(args []string, now time.Time) (arguments, error) {
	var a arguments
	if len(args) == 0 || args[0] != "run" {
		return a, errors.New("the command is run")
	}
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	months := flags.Int("months", 6, "")
	today := now.UTC().Format(time.DateOnly)
	asOf := flags.String("as-of", today, "")
	// The flag package stops at the first other argument, so parse again after each one.
	var names []string
	for rest := args[1:]; ; rest = flags.Args()[1:] {
		if err := flags.Parse(rest); err != nil {
			return a, err
		}
		if flags.NArg() == 0 {
			break
		}
		names = append(names, flags.Arg(0))
	}
	if len(names) != 1 || !repoName.MatchString(names[0]) || strings.HasSuffix(names[0], "/.") || strings.HasSuffix(names[0], "/..") {
		return a, errors.New("give one repository as owner/repo")
	}
	if *months < 1 || *months > maxMonths {
		return a, fmt.Errorf("--months must be from 1 to %d", maxMonths)
	}
	date, err := time.Parse(time.DateOnly, *asOf)
	if err != nil {
		return a, fmt.Errorf("--as-of %q is not a YYYY-MM-DD date", *asOf)
	}
	// A future day would be saved empty and reused once it has merges.
	if *asOf > today {
		return a, fmt.Errorf("--as-of %s is after today (%s, UTC)", *asOf, today)
	}
	return arguments{repo: names[0], months: *months, asOf: date}, nil
}

func runFetch(a arguments, progress io.Writer) error {
	token, err := githubToken()
	if err != nil {
		return err
	}
	url := os.Getenv("BACKTEST_GITHUB_URL")
	if url == "" {
		url = "https://api.github.com/graphql"
	}
	return fetch.Run(fetch.Config{
		URL: url, Token: token, Repo: a.repo, Months: a.months, AsOf: a.asOf, Version: version,
		Dir:      outputDir(a.repo),
		Progress: progress, Sleep: time.Sleep,
	})
}

func outputDir(repo string) string {
	return filepath.Join(".backtest", strings.ReplaceAll(repo, "/", "__"))
}

func runMentions(a arguments, progress io.Writer) error {
	dir := outputDir(a.repo)
	if err := mentions.Run(dir); err != nil {
		return err
	}
	fmt.Fprintf(progress, "mentions: wrote %s\n", filepath.Join(dir, "pairs.jsonl"))
	return nil
}

func runJudge(a arguments, progress io.Writer) error {
	dir := outputDir(a.repo)
	if err := judge.Run(dir); err != nil {
		return err
	}
	fmt.Fprintf(progress, "judge: wrote %s\n", filepath.Join(dir, "answers.jsonl"))
	return nil
}

func githubToken() (string, error) {
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t, nil
	}
	out, err := exec.Command("gh", "auth", "token").Output()
	token := strings.TrimSpace(string(out))
	if err != nil || token == "" {
		return "", errors.New("no GitHub token: set GITHUB_TOKEN or run `gh auth login`")
	}
	return token, nil
}
