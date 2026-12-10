---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "deliver"
feature:
  id: "0109"
  slug: "readme-application-card"
  dir: "0109-readme-application-card"
---
# SPEC

## PURPOSE

Give coding agents a compact, evidence-backed entry point to an application repository and keep it current with the code.

## CONTEXT

[GH-321](https://github.com/jamesonstone/kit/issues/321). Kit already plans README changes in init and reconcile, renders one shared agent contract, and distributes managed workflow files through the scaffold planner. The optional README style rule sets the opening order and must accommodate the card.

## REQUIREMENTS

- One project-owned Markdown table in the root README, immediately under the short description. Preserve existing README content and valid cards.
- Install the upkeep instruction, workflow, and missing card through normal init and reconcile. Preview and preservation rules still apply.
- Report missing or malformed cards through the project check. Treat factual accuracy and release or deployment status as evidence that agents must review.
- On a trusted default branch in a positively identified Kit-owned repository, the workflow proposes a README-only PR when the card is absent. Preserve an existing or malformed card for human review and reuse an open proposal. Keep release and downstream rollout outside this change.

## ACCEPTED PLAN

Add an application-card parser and insert operation shared by the scaffold planner, project check, and workflow via scoped reconcile. Route upkeep through the universal contract and update Kit's README as the worked example. Install the workflow using the existing scaffold plan. Test with temporary projects and a GitHub API fixture.

## DECISIONS

Use five rows: Purpose & scope, Entry points & code map, Critical flows & dependencies, Contracts & invariants, and Validation. Distinguish this table using its first column heading. Use explicit Unknown entries for generated scaffolds instead of guessing repository facts. A malformed or duplicated table requires a reviewed edit.

Authorize automated proposal creation by exact repository identity held in a GitHub Actions repository variable set by a maintainer after ownership verification. Configuration and adoption of Kit alone do not grant write authority.

## DISCOVERIES

Kit's artifact registry records file provenance in one checkout. It does not identify a portfolio of repositories that Kit owns. The historical weekly maintenance allowlist is described in an old spec and carries no grant for this workflow.

## VALIDATION

- `go test ./... -count=1`, `make vet`, `make lint`, and `make build` passed. Formatting and diff checks found no errors.
- The built binary passed `kit check --project` with an existing nonblocking advisory for the retained references index, and `kit check readme-application-card` passed.
- Actual CLI smoke runs in scratch directories covered empty and populated init, init refusing a repeat write, reconcile preview, card and workflow installation, all three single managed rule projections, preservation of custom content, and a no-op second reconcile. Scoped reconcile changed only the README.
- `actionlint` passed. The workflow fixture executed the embedded scripts and verified a valid-card no-op, an additive proposal, duplicate prevention, retry after a commit completed, and write refusal for unowned, fork, nondefault, stale, or unsafe input.
- Hosted workflow writes and rollout were outside this validation. Kit currently has no ownership variable configured and GitHub Actions PR creation is disabled for the source repo.

## OUTCOME

Kit's README demonstrates the five-field card. Init and reconcile install the card, workflow, and upkeep instructions. The GitHub workflow is run and embedded from the same source. It reuses an open proposal across default-branch commits and can resume from an identical README-only commit if PR creation failed. Proposal branches include their base commit so an abandoned branch or closed proposal cannot block a new base.

Only `jamesonstone/kit` was positively identified for this work. A maintainer can confirm further repository owners and targets, use managed reconcile in each confirmed repository, review the resulting PRs, and enable each workflow using its exact repository variable and Actions policy once a compatible Kit release is available.

## REPOSITORY MEMORY

The README holds the project facts, the universal contract governs upkeep, and this spec records the decisions and verification.
