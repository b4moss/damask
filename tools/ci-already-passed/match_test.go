package main

import "testing"

func TestShouldSkip_EmptyCurrentTreeFailOpen(t *testing.T) {
	t.Parallel()
	if ShouldSkip("", []string{"abc"}) {
		t.Fatal("empty current tree must not skip (fail open)")
	}
}

func TestShouldSkip_NoSuccessfulTrees(t *testing.T) {
	t.Parallel()
	if ShouldSkip("tree1", nil) {
		t.Fatal("no prior trees must not skip")
	}
	if ShouldSkip("tree1", []string{}) {
		t.Fatal("empty prior trees must not skip")
	}
}

func TestShouldSkip_Match(t *testing.T) {
	t.Parallel()
	if !ShouldSkip("tree-abc", []string{"other", "tree-abc", "another"}) {
		t.Fatal("matching successful tree must skip")
	}
}

func TestShouldSkip_NoMatch(t *testing.T) {
	t.Parallel()
	if ShouldSkip("tree-abc", []string{"other", "another"}) {
		t.Fatal("non-matching trees must not skip")
	}
}

func TestShouldSkip_IgnoresEmptyPriorEntries(t *testing.T) {
	t.Parallel()
	if ShouldSkip("tree-abc", []string{"", "other"}) {
		t.Fatal("empty prior entries must not cause a false match")
	}
	if !ShouldSkip("tree-abc", []string{"", "tree-abc"}) {
		t.Fatal("valid match among empty entries must still skip")
	}
}

func TestRunProvidesEvidence(t *testing.T) {
	t.Parallel()
	jobs := []workflowJob{
		{
			Name:       "Already passed?",
			Conclusion: "success",
			Steps: []workflowStep{
				{Name: "Check if this tree already passed CI", Conclusion: "success"},
			},
		},
		{
			Name:       "Test (Go)",
			Conclusion: "success",
			Steps: []workflowStep{
				{Name: "Already passed — skip heavy steps", Conclusion: "success"},
				{Name: "Run tests", Conclusion: "skipped"},
			},
		},
	}
	if RunProvidesEvidence(jobs, "Test (Go)", "Run tests") {
		t.Fatal("skip-only run must not count as evidence")
	}

	jobs[1].Steps = []workflowStep{
		{Name: "Set up Go", Conclusion: "success"},
		{Name: "Run tests", Conclusion: "success"},
	}
	if !RunProvidesEvidence(jobs, "Test (Go)", "Run tests") {
		t.Fatal("full test run must count as evidence")
	}
}

func TestRunProvidesEvidence_MissingJobOrStep(t *testing.T) {
	t.Parallel()
	jobs := []workflowJob{
		{Name: "Lint (Go)", Conclusion: "success", Steps: []workflowStep{{Name: "Run", Conclusion: "success"}}},
	}
	if RunProvidesEvidence(jobs, "Test (Go)", "Run tests") {
		t.Fatal("missing evidence job must not count")
	}
	jobs = []workflowJob{
		{
			Name:       "Test (Go)",
			Conclusion: "success",
			Steps:       []workflowStep{{Name: "Checkout", Conclusion: "success"}},
		},
	}
	if RunProvidesEvidence(jobs, "Test (Go)", "Run tests") {
		t.Fatal("missing evidence step must not count")
	}
	if RunProvidesEvidence(nil, "Test (Go)", "Run tests") {
		t.Fatal("empty jobs must not count")
	}
	if RunProvidesEvidence(jobs, "", "Run tests") || RunProvidesEvidence(jobs, "Test (Go)", "") {
		t.Fatal("empty evidence names must not count")
	}
}

func TestRunProvidesEvidence_FailedJob(t *testing.T) {
	t.Parallel()
	jobs := []workflowJob{
		{
			Name:       "Test (Go)",
			Conclusion: "failure",
			Steps: []workflowStep{
				{Name: "Run tests", Conclusion: "failure"},
			},
		},
	}
	if RunProvidesEvidence(jobs, "Test (Go)", "Run tests") {
		t.Fatal("failed evidence job must not count")
	}
}
