---
kind: ruleset
slug: github-pr-merge
description: Merges in-scope pull requests only when the exact current head is MERGE_READY.
status: active
registry_scope: downstream
applies_to:
  - git
  - github
  - pull-request
  - merge
  - merge-queue
read_policy_default: conditional
---

# Ruleset: github-pr-merge

## Purpose

- Complete in-scope merges without repeated approvals and preserve the platform's merge gates.
- Merge only what current evidence proves ready, and report merge, deployment, and runtime as separate facts.

## Applies When

- Before any merge, merge-queue, or auto-merge action, including multi-PR and cross-repository waves.

## Rules

### Authority

- Merge when the human-assigned outcome includes landing the change or a standing grant covers it. This applies in a main thread, side chat, or delegated lane. A request limited to preparing a pull request ends at the ready pull request. Passing checks establish readiness. Delegation carries existing merge authority within scope.
- A bounded grant covers later in-scope pull requests and new heads. A commit SHA or head OID identifies readiness evidence only, never authorization; never request exact-head reauthorization. A changed in-scope head invalidates readiness, not standing authority.
- Resolve the repository, base, merge method, and material effects from the assigned scope and repository policy. Ask when they are materially ambiguous or expanding beyond the assignment. A human pause, hold, or revocation stops the affected merges and their dependents until the human resumes them.
- Never bypass branch protection, reviews, required checks, merge queues, or identity safeguards, and never use admin overrides. The only exception is `ci-outage`, which takes precedence only for hosted required checks that could not run and never permits admin overrides.

### Readiness

- Classify each pull request from current evidence as `MERGE_READY` (required checks and reviews passed on the current head, dependencies satisfied, repository policy satisfied, no excluded risk), `BLOCKED` (a gate failed or authority is missing, paused, or exceeded), or `UNKNOWN` (evidence missing, stale, or unattributable). Keep these words literal.
- Only current `MERGE_READY` pull requests merge. Verify the current diff evidence under `delivery` and all GitHub-required checks and approvals on the exact head. Pending, missing, stale, or policy-ineligible skipped checks are not passing. The only hosted CI exception is `ci-outage` with a separate human approval. GitHub's gates still apply.
- Use one complete current-state snapshot per merge wave. Wait with bounded backoff instead of repeated polling.

### Waves And Repair

- Merge dependency chains in order; independent ready pull requests may merge together. Use the repository-permitted merge method or required merge queue.
- Repair in-scope blockers on the existing pull request (merge the base in, commit, push without force), then revalidate the new head; it re-enters the wave without a new prompt. Use a replacement pull request only when the scope or architecture materially changes.
- A failure stops that pull request and its dependents only; independent ready work may continue.

### Effects

- An assigned outcome that includes standard deployment authorizes the existing approved workflow for the merged artifact and in-scope, provisioned environment. Verify the target and honor workflow gates. IAM, network, KMS, secrets, schema or data-loss changes, infrastructure creation, replacement, or deletion, and nonstandard deployments need their own approval under `infrastructure-change-approval`. Unclassified effects make a pull request `UNKNOWN`.
- A merge is not proof of deployment, runtime health, or production correctness. Report merge result, hosted workflows, deployment, and runtime state separately, with the merge commit and observed state.
- Follow `deployment-recovery` for post-merge publication and deployment recovery.
- After each confirmed merge, run `work-cleanup` for the merged lane without asking.
