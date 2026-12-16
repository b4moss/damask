// Package main implements the CI "already passed" short-circuit helper.
//
// It decides whether the current git tree SHA already appears among trees from
// successful runs of the same workflow that actually executed tests (not
// skip-only re-runs). Matching on tree SHA (not commit SHA) allows a later PR
// (e.g. dev-v* -> main) to skip heavy jobs when the merge result has the exact
// same tree as a prior green full run (typical fast-forward upper merge). If
// the merge with the base introduces new code, the tree differs and jobs run
// normally — untested code never skips.
package main

import "strings"

// workflowRunTree is one completed workflow run paired with its head commit tree.
type workflowRunTree struct {
	Conclusion string
	TreeSHA    string
}

type workflowStep struct {
	Name       string
	Conclusion string
}

type workflowJob struct {
	Name       string
	Conclusion string
	Steps      []workflowStep
}

// SuccessfulTrees returns tree SHAs from runs whose conclusion is success.
// Empty tree SHAs are omitted so they cannot false-match.
func SuccessfulTrees(runs []workflowRunTree) []string {
	out := make([]string, 0, len(runs))
	for _, r := range runs {
		if !strings.EqualFold(strings.TrimSpace(r.Conclusion), "success") {
			continue
		}
		tree := strings.TrimSpace(r.TreeSHA)
		if tree == "" {
			continue
		}
		out = append(out, tree)
	}
	return out
}

// ShouldSkip reports whether CI may short-circuit because currentTree already
// passed in a prior successful run. Empty currentTree never skips (fail open).
func ShouldSkip(currentTree string, successfulTrees []string) bool {
	currentTree = strings.TrimSpace(currentTree)
	if currentTree == "" {
		return false
	}
	for _, t := range successfulTrees {
		if t == currentTree {
			return true
		}
	}
	return false
}

// RunProvidesEvidence reports whether a workflow run's jobs show that the named
// heavy job actually ran its evidence step successfully (conclusion success,
// not skipped). Skip-only upper-merge runs must not count as evidence, or a
// chain of skips could keep untested code green after the original full run
// ages out of the API window.
func RunProvidesEvidence(jobs []workflowJob, evidenceJob, evidenceStep string) bool {
	evidenceJob = strings.TrimSpace(evidenceJob)
	evidenceStep = strings.TrimSpace(evidenceStep)
	if evidenceJob == "" || evidenceStep == "" {
		return false
	}
	for _, job := range jobs {
		if job.Name != evidenceJob {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(job.Conclusion), "success") {
			return false
		}
		for _, step := range job.Steps {
			if step.Name != evidenceStep {
				continue
			}
			return strings.EqualFold(strings.TrimSpace(step.Conclusion), "success")
		}
		return false
	}
	return false
}
