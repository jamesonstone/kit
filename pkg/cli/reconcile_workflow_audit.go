package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const serialPRStepAdvisoryThreshold = 4

// auditCIWorkflows enforces baseline CI/CD performance hygiene on repository
// GitHub Actions workflows under .github/workflows/.
func auditCIWorkflows(projectRoot string) []reconcileFinding {
	githubDir := filepath.Join(projectRoot, ".github")
	if info, err := os.Lstat(githubDir); err != nil || !info.IsDir() {
		return nil
	}
	workflowsDir := filepath.Join(githubDir, "workflows")
	info, err := os.Lstat(workflowsDir)
	if os.IsNotExist(err) || err != nil || !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(workflowsDir)
	if err != nil {
		return []reconcileFinding{newFinding(
			reconcileSeverityError,
			workflowsDir,
			fmt.Sprintf("failed to list GitHub Actions workflows: %v", err),
			"restore `.github/workflows/` readability and rerun `kit check --project`",
		)}
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if ext := strings.ToLower(filepath.Ext(entry.Name())); ext == ".yml" || ext == ".yaml" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	var findings []reconcileFinding
	for _, name := range names {
		path := filepath.Join(workflowsDir, name)
		fileInfo, statErr := os.Lstat(path)
		if statErr != nil || !fileInfo.Mode().IsRegular() {
			continue
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			findings = append(findings, newFinding(
				reconcileSeverityError,
				path,
				fmt.Sprintf("failed to read GitHub Actions workflow: %v", readErr),
				"restore workflow file readability and rerun `kit check --project`",
			))
			continue
		}
		findings = append(findings, auditSingleWorkflow(path, data)...)
	}
	return findings
}

func auditSingleWorkflow(path string, data []byte) []reconcileFinding {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return []reconcileFinding{newFinding(
			reconcileSeverityError,
			path,
			fmt.Sprintf("invalid GitHub Actions workflow YAML: %v", err),
			"fix the workflow YAML syntax and rerun `kit check --project`",
		)}
	}
	root := unwrapWorkflowDocument(&doc)
	if root == nil || root.Kind != yaml.MappingNode {
		return nil
	}

	isPR := workflowTriggersPullRequest(root)
	jobsNode := workflowMapField(root, "jobs")
	type execJob struct {
		name string
		node *yaml.Node
	}
	var execJobs []execJob
	if jobsNode != nil && jobsNode.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(jobsNode.Content); i += 2 {
			jobNode := resolveWorkflowAlias(jobsNode.Content[i+1])
			// reusable workflow caller jobs forbid timeout-minutes in GitHub Actions.
			if jobNode != nil && jobNode.Kind == yaml.MappingNode && workflowMapField(jobNode, "uses") == nil {
				execJobs = append(execJobs, execJob{name: jobsNode.Content[i].Value, node: jobNode})
			}
		}
	}

	var findings []reconcileFinding
	if isPR && !workflowCancelsInProgress(root, jobsNode) {
		findings = append(findings, newFinding(
			reconcileSeverityWarning,
			path,
			"pull-request workflow is missing `concurrency.cancel-in-progress: true`",
			"add top-level `concurrency` with a `group` and `cancel-in-progress: true` so superseded pull-request pushes stop wasting runners; see `docs/references/rules/ci-performance.md`",
		))
	}
	for _, job := range execJobs {
		if !jobHasPositiveTimeout(job.node) {
			findings = append(findings, newFinding(
				reconcileSeverityWarning,
				path,
				fmt.Sprintf("workflow job `%s` has missing or non-positive `timeout-minutes`", job.name),
				fmt.Sprintf("set a positive `timeout-minutes` on job `%s` (for example, 5-15) to prevent multi-hour hangs; see `docs/references/rules/ci-performance.md`", job.name),
			))
		}
		if isPR && jobUsesFullHistoryCheckout(job.node) {
			finding := newFinding(
				reconcileSeverityWarning,
				path,
				fmt.Sprintf("pull-request workflow job `%s` checks out full git history (`fetch-depth: 0`)", job.name),
				"use shallow checkout (default `fetch-depth: 1`) unless this job requires full git history; see `docs/references/rules/ci-performance.md`",
			)
			finding.NonBlocking = true
			findings = append(findings, finding)
		}
	}
	if isPR && len(execJobs) == 1 {
		if stepCount := countWorkflowCheckSteps(execJobs[0].node); stepCount >= serialPRStepAdvisoryThreshold {
			finding := newFinding(
				reconcileSeverityWarning,
				path,
				fmt.Sprintf("pull-request workflow runs %d check steps sequentially in a single job `%s`", stepCount, execJobs[0].name),
				"split independent checks (for example, lint, test, build) into parallel jobs when each exceeds runner startup overhead; see `docs/references/rules/ci-performance.md`",
			)
			finding.NonBlocking = true
			findings = append(findings, finding)
		}
	}
	return findings
}
