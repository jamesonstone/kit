package templates

import (
	"strconv"
	"strings"
)

// BuildAutoAssignWorkflow returns the Kit-managed GitHub Actions workflow that
// assigns issues on opening or reopening and sweeps unassigned open PRs.
func BuildAutoAssignWorkflow(assignees []string) string {
	configured := workflowAssigneeList(assignees)
	return `# Kit-managed auto-assignment workflow.
# Update github.default_assignees in .kit.yaml or $XDG_CONFIG_HOME/kit/.kit.yaml (default ~/.config/kit/.kit.yaml), then run kit reconcile.
# Assign issues on open or reopen. Sweep unassigned open PRs on the default branch.
name: Auto assign

on:
  issues:
    types: [opened, reopened]
  schedule:
    - cron: '17 * * * *'
  workflow_dispatch:

permissions: {}

jobs:
  assign:
    name: Assign initiator and configured maintainers
    if: github.event_name == 'issues'
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      issues: write

    steps:
      - name: Assign issue
        uses: actions/github-script@v9
        continue-on-error: true
        with:
          script: |
            const configured = ` + configured + `;
            const author = context.payload?.issue?.user?.login ?? null;
            const seen = new Set();
            const assignees = [];
            for (const login of [...configured, author]) {
              if (typeof login !== "string" || login.length === 0) {
                continue;
              }
              const key = login.toLowerCase();
              if (key.endsWith("[bot]")) {
                continue;
              }
              if (seen.has(key)) {
                continue;
              }
              seen.add(key);
              assignees.push(login);
            }
            if (assignees.length === 0) {
              core.info("No assignees resolved (no configured maintainers and no human initiator); skipping.");
              return;
            }
            if (author) {
              core.info("Assigning " + assignees.join(", ") + " (includes initiator " + author + ").");
            }
            await github.rest.issues.addAssignees({
              owner: context.repo.owner,
              repo: context.repo.repo,
              issue_number: context.issue.number,
              assignees,
            });

  assign-pull-requests:
    name: Assign unassigned open pull requests
    if: >-
      github.event_name == 'schedule' ||
      (github.event_name == 'workflow_dispatch' &&
      github.ref == format('refs/heads/{0}', github.event.repository.default_branch))
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      pull-requests: write
    concurrency:
      group: kit-auto-assign-pull-requests
      cancel-in-progress: false

    steps:
      - name: Assign open pull requests
        uses: actions/github-script@v9
        with:
          script: |
            if (context.eventName === "workflow_dispatch") {
              // Actions expressions compare branch names case-insensitively.
              const branch = context.payload.repository?.default_branch;
              if (!branch || context.ref !== "refs/heads/" + branch) {
                return;
              }
            }

            const configured = ` + configured + `;
            const pulls = await github.paginate(
              github.rest.pulls.list,
              { ...context.repo, state: "open", per_page: 100 },
              ({ data }) => data.filter(pull => !pull.assignees?.length),
            );
            if (pulls.length === 0) {
              return;
            }

            const users = await github.paginate(github.rest.issues.listAssignees, {
              ...context.repo,
              per_page: 100,
            });
            const eligible = new Map(users
              .filter(user => user.type === "User" && !user.login.toLowerCase().endsWith("[bot]"))
              .map(user => [user.login.toLowerCase(), user.login]));
            const maintainers = configured.map(login => eligible.get(login.toLowerCase())).filter(Boolean);
            const owner = eligible.get(context.repo.owner.toLowerCase());

            const eligibleAuthor = async (user, number) => {
              if (user?.type !== "User" || user.login.toLowerCase().endsWith("[bot]")) {
                return;
              }
              const login = eligible.get(user.login.toLowerCase());
              if (login) {
                return login;
              }
              try {
                // A fork author can be assignable only on their own PR.
                await github.rest.issues.checkUserCanBeAssignedToIssue({
                  ...context.repo,
                  issue_number: number,
                  assignee: user.login,
                });
                return user.login;
              } catch (error) {
                if (error.status !== 404) {
                  throw error;
                }
              }
            };

            for (const pull of pulls) {
              try {
                const author = await eligibleAuthor(pull.user, pull.number);
                const candidates = author ? [...maintainers, author] : maintainers;
                const assignees = [...new Set(candidates)].slice(0, 10);
                if (assignees.length === 0 && owner) {
                  assignees.push(owner);
                }
                const { data: current } = await github.rest.pulls.get({
                  ...context.repo,
                  pull_number: pull.number,
                });
                if (current.state !== "open" || current.assignees?.length) {
                  continue;
                }
                if (assignees.length === 0) {
                  throw new Error("Configure an eligible human in github.default_assignees and reconcile.");
                }

                const { data } = await github.rest.issues.addAssignees({
                  ...context.repo,
                  issue_number: pull.number,
                  assignees,
                });
                if (!data.assignees?.length) {
                  throw new Error("GitHub returned no assignees.");
                }
                core.info("PR #" + pull.number + " assignees: " + data.assignees.map(user => user.login).join(", "));
              } catch (error) {
                core.setFailed("PR #" + pull.number + " assignment failed: " + error.message);
              }
            }
`
}

func workflowAssigneeList(assignees []string) string {
	var builder strings.Builder
	builder.WriteByte('[')
	for i, assignee := range assignees {
		if i > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString("\n              ")
		builder.WriteString(strconv.Quote(assignee))
	}
	if len(assignees) > 0 {
		builder.WriteString("\n            ")
	}
	builder.WriteByte(']')
	return builder.String()
}
