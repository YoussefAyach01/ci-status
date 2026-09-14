package main

import "testing"

func TestParseArgs(t *testing.T) {
	watch, repos, err := parseArgs([]string{"--watch", "foo/bar", "baz/qux"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !watch {
		t.Error("expected watch=true")
	}
	if len(repos) != 2 || repos[0] != "foo/bar" || repos[1] != "baz/qux" {
		t.Errorf("unexpected repos: %v", repos)
	}
}

func TestParseArgsNoRepos(t *testing.T) {
	if _, _, err := parseArgs([]string{"--watch"}); err == nil {
		t.Error("expected error when no repos given")
	}
}

func TestParseArgsInvalidRepo(t *testing.T) {
	if _, _, err := parseArgs([]string{"not-a-repo"}); err == nil {
		t.Error("expected error for repo missing owner/")
	}
}

func TestFormatRun(t *testing.T) {
	run := &WorkflowRun{Status: "completed", Conclusion: "success", HeadBranch: "main", DisplayTitle: "Fix bug"}
	out := formatRun("me/thing", run)
	if !contains(out, "me/thing") || !contains(out, "success") || !contains(out, "main") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("short", 40); got != "short" {
		t.Errorf("expected unchanged, got %q", got)
	}
	got := truncate("this is a very long title that should be cut", 10)
	if runeCount := len([]rune(got)); runeCount != 10 {
		t.Errorf("expected 10 runes, got %d (%q)", runeCount, got)
	}
	if got[len(got)-len("…"):] != "…" {
		t.Errorf("expected ellipsis suffix, got %q", got)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
