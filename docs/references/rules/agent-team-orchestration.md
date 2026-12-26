---
kind: ruleset
slug: agent-team-orchestration
description: Coordinates scoped work and delivery across agent contexts.
status: active
registry_scope: downstream
applies_to:
  - coding-agent
  - workflow
  - subagent
  - verification
read_policy_default: conditional
---

# Ruleset: agent-team-orchestration

## Purpose

- Let agents use their host's native subagents and parallelism wherever that improves correctness or speed.
- Carry the assigned authority across agent contexts and prevent conflicting writes.
- Keep reports truthful about what actually ran.

Kit does not inspect agent rosters, choose models, launch agents, or supervise them. The active coding agent decides topology with the controls its host actually exposes.

## Applies When

- Work spans main threads, side chats, subagents, or parallel workers.
- A report claims parallel execution or independent verification.

## Rules

- Decompose when independent investigation, implementation, or verification lanes clearly help; keep tightly coupled or small work in one agent. No recorded topology decision or manifest is required.
- Main threads, side chats, and subagents can complete assigned work autonomously. In scope, this includes issues, branches, edits, commits, pushes, pull requests, merges, and standard deployments. An assignment can carry existing authority within its scope. It cannot expand the human's scope or grant host permissions, tool approvals, or credentials. Follow the same delivery and verification rules in every context.
- Never let two agents write overlapping files concurrently. Assign one owner to each shared lane and delivery action. Use separate worktrees for concurrent write lanes. The coordinating agent reconciles outcomes and reports the combined result.
- Give each delegated agent the goal, targets, permitted actions, constraints, and expected evidence. Keep explicit read-only assignments and holds in force.
- Verify delegated results against the current source before relying on them. Reuse their verified diff and validation evidence while it still matches the current change.
- Report only real topology: never describe a logical lane, a task list, or supervisor self-review as a separate agent or independent verification. When a requested control (a specific model, parallelism, or fresh verifier) is unavailable, say so and continue in the best available configuration.

## Anti-Patterns

- Writing manifests, lifecycle states, or topology records that no one consumes.
- Parallel agents editing the same file.
- Acting outside the assigned lane or duplicating another agent's delivery action.
- Claiming independent verification that the primary agent performed itself.

## Verification

- Each integrated change has a verified diff and validation for the applicable head.
- The final report states which work ran in separate agents only when it did.

## Examples

```text
Three independent read-only investigations run as subagents; the primary agent
integrates their findings, implements the change, and runs validation.
```

```text
A side chat assigned a documentation fix verifies the diff and opens its PR.
A subagent assigned to land a separate fix can merge it when it is MERGE_READY.
```
