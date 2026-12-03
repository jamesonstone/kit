package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const serialPRStepAdvisoryThreshold = 4

var workflowSetupActionPrefixes = []string{
	"actions/checkout@", "actions/setup-", "actions/cache",
	"actions/upload-artifact@", "actions/download-artifact@",
	"docker/setup-", "docker/login-action@",
	"aws-actions/configure-aws-credentials@",
	"astral-sh/setup-uv@", "oven-sh/setup-bun@", "pnpm/action-setup@",
	"ruby/setup-ruby@", "dtolnay/rust-toolchain@", "swatinem/rust-cache@",
	"taiki-e/install-action@",
}

// auditCIWorkflows enforces baseline CI/CD performance hygiene on repository
// GitHub Actions workflows under .github/workflows/.
func auditCIWorkflows(projectRoot string) []reconcileFinding {
	workflowsDir := filepath.Join(projectRoot, ".github", "workflows")
	info, err := os.Lstat(workflowsDir)
	if os.IsNotExist(err) || err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	entries, err := os.ReadDir(workflowsDir)
	if err != nil {
		return nil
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
		if statErr != nil || !fileInfo.Mode().IsRegular() || fileInfo.Mode()&os.ModeSymlink != 0 {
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
			jobNode := jobsNode.Content[i+1]
			// reusable workflow caller jobs forbid timeout-minutes in GitHub Actions.
			if jobNode.Kind == yaml.MappingNode && workflowMapField(jobNode, "uses") == nil {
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
			"add top-level `concurrency` with `cancel-in-progress: true` so superseded pull-request pushes stop wasting runners; see `docs/references/rules/ci-performance.md`",
		))
	}
	for _, job := range execJobs {
		if !jobHasPositiveTimeout(job.node) {
			findings = append(findings, newFinding(
				reconcileSeverityWarning,
				path,
				fmt.Sprintf("workflow job `%s` is missing explicit `timeout-minutes`", job.name),
				fmt.Sprintf("set `timeout-minutes` on job `%s` (for example, 5-15) to prevent multi-hour hangs; see `docs/references/rules/ci-performance.md`", job.name),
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

func unwrapWorkflowDocument(node *yaml.Node) *yaml.Node {
	if node != nil && node.Kind == yaml.DocumentNode && len(node.Content) == 1 {
		return node.Content[0]
	}
	return node
}

func workflowMapField(node *yaml.Node, key string) *yaml.Node {
	node = unwrapWorkflowDocument(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func workflowTriggersPullRequest(root *yaml.Node) bool {
	onNode := workflowMapField(root, "on")
	if onNode == nil {
		return false
	}
	switch onNode.Kind {
	case yaml.ScalarNode:
		return strings.TrimSpace(onNode.Value) == "pull_request"
	case yaml.SequenceNode:
		for _, item := range onNode.Content {
			if item.Kind == yaml.ScalarNode && strings.TrimSpace(item.Value) == "pull_request" {
				return true
			}
		}
	case yaml.MappingNode:
		return workflowMapField(onNode, "pull_request") != nil
	}
	return false
}

func workflowCancelsInProgress(root, jobsNode *yaml.Node) bool {
	if nodeCancelsInProgress(workflowMapField(root, "concurrency")) {
		return true
	}
	if jobsNode == nil || jobsNode.Kind != yaml.MappingNode || len(jobsNode.Content) == 0 {
		return false
	}
	checked := 0
	for i := 0; i+1 < len(jobsNode.Content); i += 2 {
		jobNode := jobsNode.Content[i+1]
		if jobNode.Kind != yaml.MappingNode || workflowMapField(jobNode, "uses") != nil {
			continue
		}
		checked++
		if !nodeCancelsInProgress(workflowMapField(jobNode, "concurrency")) {
			return false
		}
	}
	return checked > 0
}

func nodeCancelsInProgress(concurrencyNode *yaml.Node) bool {
	if concurrencyNode == nil || concurrencyNode.Kind != yaml.MappingNode {
		return false
	}
	cancel := workflowMapField(concurrencyNode, "cancel-in-progress")
	if cancel == nil || cancel.Kind != yaml.ScalarNode {
		return false
	}
	val := strings.TrimSpace(cancel.Value)
	return strings.EqualFold(val, "true") || strings.Contains(val, "${{")
}

func jobHasPositiveTimeout(jobNode *yaml.Node) bool {
	timeout := workflowMapField(jobNode, "timeout-minutes")
	if timeout == nil || timeout.Kind != yaml.ScalarNode {
		return false
	}
	val := strings.TrimSpace(timeout.Value)
	if strings.Contains(val, "${{") {
		return true
	}
	minutes, err := strconv.Atoi(val)
	return err == nil && minutes > 0
}

func jobUsesFullHistoryCheckout(jobNode *yaml.Node) bool {
	steps := workflowMapField(jobNode, "steps")
	if steps == nil || steps.Kind != yaml.SequenceNode {
		return false
	}
	for _, step := range steps.Content {
		uses := workflowMapField(step, "uses")
		if uses == nil || uses.Kind != yaml.ScalarNode {
			continue
		}
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(uses.Value)), "actions/checkout@") {
			continue
		}
		depth := workflowMapField(workflowMapField(step, "with"), "fetch-depth")
		if depth != nil && depth.Kind == yaml.ScalarNode && strings.TrimSpace(depth.Value) == "0" {
			return true
		}
	}
	return false
}

func countWorkflowCheckSteps(jobNode *yaml.Node) int {
	steps := workflowMapField(jobNode, "steps")
	if steps == nil || steps.Kind != yaml.SequenceNode {
		return 0
	}
	count := 0
	for _, step := range steps.Content {
		if step.Kind != yaml.MappingNode {
			continue
		}
		if uses := workflowMapField(step, "uses"); uses != nil && uses.Kind == yaml.ScalarNode {
			if !isWorkflowSetupAction(uses.Value) {
				count++
			}
			continue
		}
		if workflowMapField(step, "run") != nil {
			count++
		}
	}
	return count
}

func isWorkflowSetupAction(uses string) bool {
	lower := strings.ToLower(strings.TrimSpace(uses))
	for _, prefix := range workflowSetupActionPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}
