package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	httpTimeout       = 45 * time.Second
	httpStatusOKMax   = 299
	truncateBodyChars = 200
	githubOutputPerm  = 0o600
)

func main() {
	repo := envOr("GITHUB_REPOSITORY", "")
	token := envOr("GITHUB_TOKEN", "")
	workflowFile := envOr("CI_WORKFLOW_FILE", "")
	evidenceJob := envOr("CI_EVIDENCE_JOB", "Test (Go)")
	evidenceStep := envOr("CI_EVIDENCE_STEP", "Run tests")
	apiURL := strings.TrimRight(envOr("GITHUB_API_URL", "https://api.github.com"), "/")

	if repo == "" || workflowFile == "" {
		fmt.Fprintln(os.Stderr, "ci-already-passed: GITHUB_REPOSITORY and CI_WORKFLOW_FILE are required")
		printOutput(false, "", "missing required env")
		os.Exit(0)
	}

	ctx := context.Background()
	treeSHA, err := gitTreeSHA(ctx)
	if err != nil || treeSHA == "" {
		fmt.Fprintf(os.Stderr, "ci-already-passed: resolve tree: %v\n", err)
		printOutput(false, "", "could not resolve HEAD tree")
		os.Exit(0)
	}

	client := &http.Client{Timeout: httpTimeout}
	runs, err := listSuccessfulRuns(ctx, client, apiURL, repo, workflowFile, token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ci-already-passed: list runs: %v\n", err)
		printOutput(false, treeSHA, "API error; running jobs (fail open)")
		os.Exit(0)
	}

	trees := make([]workflowRunTree, 0, len(runs))
	for _, run := range runs {
		if run.HeadSHA == "" || run.ID == 0 {
			continue
		}
		jobs, jerr := listRunJobs(ctx, client, apiURL, repo, run.ID, token)
		if jerr != nil {
			fmt.Fprintf(os.Stderr, "ci-already-passed: run %d jobs: %v\n", run.ID, jerr)
			continue
		}
		if !RunProvidesEvidence(jobs, evidenceJob, evidenceStep) {
			continue
		}
		tree, terr := commitTreeSHA(ctx, client, apiURL, repo, run.HeadSHA, token)
		if terr != nil {
			fmt.Fprintf(os.Stderr, "ci-already-passed: commit %s tree: %v\n", run.HeadSHA, terr)
			continue
		}
		trees = append(trees, workflowRunTree{Conclusion: run.Conclusion, TreeSHA: tree})
	}

	skip := ShouldSkip(treeSHA, SuccessfulTrees(trees))
	reason := "no prior full successful run with the same tree"
	if skip {
		reason = "tree already passed this workflow with a full test run"
	}
	printOutput(skip, treeSHA, reason)
}

func printOutput(skip bool, treeSHA, reason string) {
	skipVal := "false"
	if skip {
		skipVal = "true"
	}
	_, _ = fmt.Fprintf(os.Stdout, "skip=%s\n", skipVal)
	_, _ = fmt.Fprintf(os.Stdout, "tree=%s\n", treeSHA)
	_, _ = fmt.Fprintf(os.Stdout, "reason=%s\n", reason)
	if out := os.Getenv("GITHUB_OUTPUT"); out != "" {
		// GITHUB_OUTPUT is set by Actions to a runner-controlled path.
		f, err := os.OpenFile(out, os.O_APPEND|os.O_WRONLY, githubOutputPerm) //nolint:gosec // trusted Actions path
		if err == nil {
			_, _ = fmt.Fprintf(f, "skip=%s\ntree=%s\nreason=%s\n", skipVal, treeSHA, reason)
			_ = f.Close()
		}
	}
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func gitTreeSHA(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "HEAD^{tree}")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

type ghWorkflowRuns struct {
	WorkflowRuns []struct {
		ID         int64  `json:"id"`
		HeadSHA    string `json:"head_sha"`
		Conclusion string `json:"conclusion"`
		Status     string `json:"status"`
	} `json:"workflow_runs"`
}

type runRef struct {
	ID         int64
	HeadSHA    string
	Conclusion string
}

func listSuccessfulRuns(
	ctx context.Context,
	client *http.Client,
	apiURL, repo, workflowFile, token string,
) ([]runRef, error) {
	url := fmt.Sprintf(
		"%s/repos/%s/actions/workflows/%s/runs?status=completed&conclusion=success&per_page=50",
		apiURL, repo, workflowFile,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	setGitHubHeaders(req, token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode > httpStatusOKMax {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(body), truncateBodyChars))
	}
	var parsed ghWorkflowRuns
	if err = json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	out := make([]runRef, 0, len(parsed.WorkflowRuns))
	for _, r := range parsed.WorkflowRuns {
		out = append(out, runRef{ID: r.ID, HeadSHA: r.HeadSHA, Conclusion: r.Conclusion})
	}
	return out, nil
}

type ghJobs struct {
	Jobs []struct {
		Name       string `json:"name"`
		Conclusion string `json:"conclusion"`
		Steps      []struct {
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
		} `json:"steps"`
	} `json:"jobs"`
}

func listRunJobs(
	ctx context.Context,
	client *http.Client,
	apiURL, repo string,
	runID int64,
	token string,
) ([]workflowJob, error) {
	url := fmt.Sprintf("%s/repos/%s/actions/runs/%d/jobs?per_page=100", apiURL, repo, runID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	setGitHubHeaders(req, token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode > httpStatusOKMax {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(body), truncateBodyChars))
	}
	var parsed ghJobs
	if err = json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	out := make([]workflowJob, 0, len(parsed.Jobs))
	for _, j := range parsed.Jobs {
		steps := make([]workflowStep, 0, len(j.Steps))
		for _, s := range j.Steps {
			steps = append(steps, workflowStep{Name: s.Name, Conclusion: s.Conclusion})
		}
		out = append(out, workflowJob{Name: j.Name, Conclusion: j.Conclusion, Steps: steps})
	}
	return out, nil
}

type ghCommit struct {
	Tree struct {
		SHA string `json:"sha"`
	} `json:"tree"`
}

func commitTreeSHA(
	ctx context.Context,
	client *http.Client,
	apiURL, repo, commitSHA, token string,
) (string, error) {
	url := fmt.Sprintf("%s/repos/%s/git/commits/%s", apiURL, repo, commitSHA)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	setGitHubHeaders(req, token)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode > httpStatusOKMax {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(body), truncateBodyChars))
	}
	var parsed ghCommit
	if err = json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	return parsed.Tree.SHA, nil
}

func setGitHubHeaders(req *http.Request, token string) {
	req.Header.Set("Accept", "application/vnd.github+json")
	// canonicalheader wants this casing for the GitHub API version header.
	req.Header.Set("X-Github-Api-Version", "2022-11-28")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
