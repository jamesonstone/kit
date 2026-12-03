package cli

import (
	"math"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var workflowSetupActionPrefixes = []string{
	"actions/checkout@", "actions/setup-", "actions/cache",
	"actions/upload-artifact@", "actions/download-artifact@",
	"docker/setup-", "docker/login-action@",
	"aws-actions/configure-aws-credentials@",
	"astral-sh/setup-uv@", "oven-sh/setup-bun@", "pnpm/action-setup@",
	"ruby/setup-ruby@", "dtolnay/rust-toolchain@", "swatinem/rust-cache@",
	"taiki-e/install-action@",
}

func unwrapWorkflowDocument(node *yaml.Node) *yaml.Node {
	if node != nil && node.Kind == yaml.DocumentNode && len(node.Content) == 1 {
		node = node.Content[0]
	}
	return resolveWorkflowAlias(node)
}

func resolveWorkflowAlias(node *yaml.Node) *yaml.Node {
	for depth := 0; node != nil && node.Kind == yaml.AliasNode && node.Alias != nil && depth < 16; depth++ {
		node = node.Alias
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
			return resolveWorkflowAlias(node.Content[i+1])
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
			item = resolveWorkflowAlias(item)
			if item != nil && item.Kind == yaml.ScalarNode && strings.TrimSpace(item.Value) == "pull_request" {
				return true
			}
		}
	case yaml.MappingNode:
		prNode := workflowMapField(onNode, "pull_request")
		if prNode == nil {
			return false
		}
		return !isClosedOnlyPullRequestTrigger(prNode)
	}
	return false
}

func isClosedOnlyPullRequestTrigger(prNode *yaml.Node) bool {
	typesNode := workflowMapField(prNode, "types")
	if typesNode == nil {
		return false
	}
	if typesNode.Kind == yaml.ScalarNode {
		return strings.TrimSpace(typesNode.Value) == "closed"
	}
	if typesNode.Kind == yaml.SequenceNode && len(typesNode.Content) > 0 {
		for _, item := range typesNode.Content {
			item = resolveWorkflowAlias(item)
			if item == nil || item.Kind != yaml.ScalarNode || strings.TrimSpace(item.Value) != "closed" {
				return false
			}
		}
		return true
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
		jobNode := resolveWorkflowAlias(jobsNode.Content[i+1])
		if jobNode == nil || jobNode.Kind != yaml.MappingNode {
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
	group := workflowMapField(concurrencyNode, "group")
	if group == nil || group.Kind != yaml.ScalarNode || strings.TrimSpace(group.Value) == "" {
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
	minutes, err := strconv.ParseFloat(val, 64)
	return err == nil && !math.IsNaN(minutes) && !math.IsInf(minutes, 0) && minutes > 0
}

func jobUsesFullHistoryCheckout(jobNode *yaml.Node) bool {
	steps := workflowMapField(jobNode, "steps")
	if steps == nil || steps.Kind != yaml.SequenceNode {
		return false
	}
	for _, step := range steps.Content {
		step = resolveWorkflowAlias(step)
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
		step = resolveWorkflowAlias(step)
		if step == nil || step.Kind != yaml.MappingNode {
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
