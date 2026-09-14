package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WorkflowRun is the subset of GitHub's Actions run object this tool needs.
// See https://docs.github.com/en/rest/actions/workflow-runs
type WorkflowRun struct {
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	HeadBranch   string `json:"head_branch"`
	DisplayTitle string `json:"display_title"`
}

type runsResponse struct {
	WorkflowRuns []WorkflowRun `json:"workflow_runs"`
}

type githubClient struct {
	token      string
	httpClient *http.Client
	baseURL    string
}

func newGitHubClient(token string) *githubClient {
	return &githubClient{
		token:      token,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    "https://api.github.com",
	}
}

// latestRun returns the most recent workflow run for "owner/repo".
func (c *githubClient) latestRun(repo string) (*WorkflowRun, error) {
	url := fmt.Sprintf("%s/repos/%s/actions/runs?per_page=1", c.baseURL, repo)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api returned %s", resp.Status)
	}

	var parsed runsResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	if len(parsed.WorkflowRuns) == 0 {
		return nil, fmt.Errorf("no workflow runs found")
	}
	return &parsed.WorkflowRuns[0], nil
}
