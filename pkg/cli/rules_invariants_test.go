package cli

import (
	"context"
	"strings"
	"testing"
)

// ruleInvariants pins one marker per safety-relevant invariant in each shipped
// rule. Markers pin meaning, not prose; reword freely while keeping each stated.
var ruleInvariants = map[string][]string{
	"delivery": {
		"Default to a new lane without asking",
		"reuses that pull request's head branch",
		"Never ask the user to choose between lanes",
		"The primary checkout is read-only except for the default-branch fast-forward",
		"except for the default-branch fast-forward in `work-cleanup` and user-requested local SOPs",
		"Never add co-author trailers",
		"Assign every created or reused issue and pull request to the human",
		"Never commit to the default or a protected branch, force-push, or rewrite pushed history",
		"Stage explicit paths only",
		"Verified when",
		"verify the complete diff against the current base",
		"The agent doing the work may perform this check in any authorized context",
		"when the human, repository, or platform requires it",
		"Describe a self-check as a verified diff check",
		"reviewed base and head or identifiable diff snapshot",
		"Reverify substantive changes after review",
		"For minor edits, record a verified diff",
	},
	"github-pr-merge": {
		"Merge when the human-assigned outcome includes landing the change",
		"A request limited to preparing a pull request ends at the ready pull request",
		"GitHub-required checks and approvals on the exact head",
		"never request exact-head reauthorization",
		"Only current `MERGE_READY` pull requests merge",
		"A human pause, hold, or revocation stops",
		"Never bypass branch protection",
		"A merge is not proof of deployment",
		"The only exception is `ci-outage`, which takes precedence only for hosted required checks that could not run",
		"never permits admin overrides",
	},
	"ci-outage": {
		"A hosted CI outage is not a blocker",
		"because of a provider outage or exhausted minutes or billing",
		"It never applies to a check that ran and failed",
		"It covers later in-scope merges while the outage lasts",
		"This rule is an explicit exception to two merge gates",
		"It takes precedence over those gates only for hosted checks that could not run",
		"Never report a not-run hosted check as passed",
		"The human's first bypass approval is a standing grant",
		"It does not create merge authority",
		"must pass on the exact head being merged",
		"Never use admin overrides",
		"post a pull-request comment that names the outage, the local validation commands, their results, and the head SHA",
		"Re-run CI on every pull request merged under the bypass",
		"stop using the bypass",
	},
	"infrastructure-change-approval": {
		"present one outline",
		"Get one explicit approval for that batch",
		"Deleting, destroying, or removing infrastructure always needs explicit confirmation",
		"when the assigned outcome or a standing grant includes that deployment",
		"A task without a deployment outcome gives no deployment authority",
	},
	"deletion-safety": {
		"An unqualified \"delete\" or \"remove\" means a recoverable soft delete",
		"get a specific human confirmation for those targets",
		"if they changed, outline and confirm again",
	},
	"slack-read-only": {
		"Never post, reply, react, edit, delete, forward, share, or change channel state without approval",
		"Approval is single-use",
	},
	"aws-agent-toolkit-guidance": {
		"run `kit aws verify`",
		"never fall back to default, ambient, or other profiles",
		"Never read secret values into the session",
	},
	"testing-and-environment-validation": {
		"they stay primary",
		"Agents may drive any browser session the host exposes",
		"never touch customer data",
		"Follow `ci-performance`",
	},
	"ci-performance": {
		"separate parallel jobs",
		"Longest Processing Time",
		"Default pull-request checkouts to shallow history",
		"Isolate untrusted pull-request caches from trusted release and deployment caches",
		"cancel-in-progress: true",
		"explicit `timeout-minutes`",
		"Never use predictive or speculative test selection to skip unit tests",
		"Record target p50/p95 PR CI duration",
	},
	"agent-team-orchestration": {
		"Main threads, side chats, and subagents can complete assigned work autonomously",
		"commits, pushes, pull requests, merges, and standard deployments",
		"It cannot expand the human's scope or grant host permissions",
		"Assign one owner to each shared lane and delivery action",
		"Never let two agents write overlapping files concurrently",
		"Report only real topology",
	},
	"shell-environment": {
		"Use each team member's own approved host configuration",
		"Read `.kit.yaml` `shell.command` first",
		"child processes inherit only exported variables",
		"it does not launch a shell",
		"Preserve each script's declared interpreter",
		"A `login=true` setting alone does not prove interactive startup",
		"Use the live files through normal startup",
		"Do not silently approve `.envrc`",
		"Never dump `env`, `printenv`, shell state, startup-file contents, or credentials",
		"Shell initialization cannot grant network, sandbox, filesystem, authentication, or service permissions",
		"After an explicit policy denial, stop the denied action",
	},
	"local-runtime-lifecycle": {
		"Run one runtime per project",
		"Never start beside it",
		"each window can outlive `rungrid down`",
		"Never run it in a loop, in a retry, or as a post-merge step",
		"Never kill by a broad name pattern",
	},
	"deadline-mode": {
		"Only when the user explicitly declares a real deadline",
		"Never weaken merge authority",
	},
	"architecture-diagrams": {
		"Write a compact, tool-neutral graph before any SVG",
		"Do not use force-directed layout, physics, or random jitter",
		"prefers-reduced-motion: reduce",
		"Do not invent services to fill a layout",
		"(phase - 1) * 0.35s",
		"GitHub Markdown strips",
	},
}

func TestShippedRulesKeepTheirInvariants(t *testing.T) {
	registry, err := embeddedRulesetRegistry(context.Background())
	if err != nil {
		t.Fatalf("embeddedRulesetRegistry() error = %v", err)
	}
	bySlug := map[string]string{}
	for _, item := range registry {
		bySlug[item.Slug] = strings.Join(strings.Fields(item.Content), " ")
	}
	for slug, markers := range ruleInvariants {
		content, ok := bySlug[slug]
		if !ok {
			t.Errorf("rule %s is not shipped", slug)
			continue
		}
		for _, marker := range markers {
			if !strings.Contains(content, marker) {
				t.Errorf("rule %s lost invariant %q", slug, marker)
			}
		}
	}
	for _, retired := range []string{"CAPABILITY_NEGOTIATING", "Capability Manifest", "single-lane, because", "Pull-Request Landing Plan", "Delivery Contract:"} {
		for slug, content := range bySlug {
			if strings.Contains(content, retired) {
				t.Errorf("rule %s reintroduced retired ceremony %q", slug, retired)
			}
		}
	}
	for _, retired := range []string{"Never drive the user's active browser profile", "Prefer the host's built-in or an isolated browser"} {
		if strings.Contains(bySlug["testing-and-environment-validation"], retired) {
			t.Errorf("rule testing-and-environment-validation reintroduced retired browser restriction %q", retired)
		}
	}
}
