// Command ci-status prints the latest GitHub Actions workflow run for one
// or more repositories, and can optionally poll until each run finishes.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	watch, repos, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ci-status:", err)
		fmt.Fprintln(os.Stderr, "usage: ci-status [--watch] owner/repo [owner/repo...]")
		os.Exit(2)
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "ci-status: GITHUB_TOKEN is not set")
		os.Exit(2)
	}

	client := newGitHubClient(token)

	exitCode := 0
	for {
		done := true
		for _, repo := range repos {
			run, err := client.latestRun(repo)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%-30s error: %v\n", repo, err)
				exitCode = 1
				continue
			}
			fmt.Println(formatRun(repo, run))
			if run.Status != "completed" {
				done = false
			} else if run.Conclusion != "success" {
				exitCode = 1
			}
		}
		if !watch || done {
			break
		}
		fmt.Println(strings.Repeat("-", 60))
		time.Sleep(10 * time.Second)
	}
	os.Exit(exitCode)
}

func parseArgs(args []string) (watch bool, repos []string, err error) {
	for _, a := range args {
		if a == "--watch" || a == "-w" {
			watch = true
			continue
		}
		if !strings.Contains(a, "/") {
			return false, nil, fmt.Errorf("invalid repo %q, expected owner/repo", a)
		}
		repos = append(repos, a)
	}
	if len(repos) == 0 {
		return false, nil, fmt.Errorf("no repositories given")
	}
	return watch, repos, nil
}

func formatRun(repo string, run *WorkflowRun) string {
	state := run.Status
	if run.Status == "completed" {
		state = run.Conclusion
	}
	icon := "?"
	switch state {
	case "success":
		icon = "OK"
	case "failure", "cancelled", "timed_out":
		icon = "FAIL"
	case "in_progress", "queued", "waiting":
		icon = "..."
	}
	return fmt.Sprintf("%-30s [%-4s] %-10s %-20s %s", repo, icon, state, run.HeadBranch, truncate(run.DisplayTitle, 40))
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
