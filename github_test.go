package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestRunSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing/incorrect auth header: %q", r.Header.Get("Authorization"))
		}
		resp := runsResponse{WorkflowRuns: []WorkflowRun{
			{Status: "completed", Conclusion: "success", HeadBranch: "main", DisplayTitle: "Deploy"},
		}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newGitHubClient("test-token")
	client.baseURL = server.URL

	run, err := client.latestRun("me/thing")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if run.Conclusion != "success" {
		t.Errorf("expected success, got %q", run.Conclusion)
	}
}

func TestLatestRunNoRuns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(runsResponse{})
	}))
	defer server.Close()

	client := newGitHubClient("test-token")
	client.baseURL = server.URL

	if _, err := client.latestRun("me/thing"); err == nil {
		t.Error("expected error when no runs found")
	}
}

func TestLatestRunHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := newGitHubClient("bad-token")
	client.baseURL = server.URL

	if _, err := client.latestRun("me/thing"); err == nil {
		t.Error("expected error on non-200 response")
	}
}
