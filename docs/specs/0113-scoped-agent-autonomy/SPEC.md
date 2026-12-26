---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "validate"
feature:
  id: "0113"
  slug: "scoped-agent-autonomy"
  dir: "0113-scoped-agent-autonomy"
---
# Scoped agent autonomy

## PURPOSE

Let any authorized agent context complete assigned engineering work with the same delivery rules. Use direct evidence of the change to decide whether a pull request is ready.

## CONTEXT

The universal contract and orchestration rule prohibited delegated Git and GitHub actions. Delivery also required another agent to review each pull request before opening, which could block a verified change in a host without delegation.

## REQUIREMENTS

- An agent in a main thread, side chat, or delegated lane can use the authority attached to its assignment. Delivery includes merge and standard deployment when the assigned outcome includes them.
- Record verified diff and validation evidence for the current change. An independent reviewer is optional under Kit's default. Honor separate review and check requirements from the human, repository, or platform.
- Keep host permissions, worktree ownership, target verification, explicit limits, and exceptional approvals intact. Assign ownership so work on shared files and delivery actions stays coordinated.

## ACCEPTED PLAN

1. Update the canonical contract and the delivery, delegation, merge, CI outage, and infrastructure rules together.
2. Update the evidence template and keep exact prior templates recognizable for reconciliation. Render the repository's managed entry files and refresh hashes for the revised rules.
3. Verify the embedded rules, scaffold and reconcile behavior, and exact-head delivery. Prepare the approved companion website pull request separately.

## DECISIONS

- Authority follows the task and carries through delegation within scope. The delivery endpoint determines whether merge and deployment are part of that scope.
- An existing approved workflow and a provisioned environment define standard deployment. Infrastructure and nonstandard effects follow the existing approval rules.
- A verified diff check covers the complete change and current validation. Record who performed it and distinguish it from independent review.

## DISCOVERIES

The restriction was repeated in the generated contract, contextual rules, template, and invariant tests. Each surface must express the same policy.

## VALIDATION

Go tests, vet, lint, the binary build, and Kit project and feature checks passed locally. Reconciliation tests cover both providers, exact prior PR templates, and preservation of project edits. Fresh-session behavior comparison was outside the available verification in this side chat.

## OUTCOME

Kit's canonical files and shipped copies now apply the same task authority and verified review rules across agent contexts. Hosted delivery and the companion post are tracked by their pull requests.

## REPOSITORY MEMORY

The universal contract and contextual rules are the canonical policy. The PR template records its delivery evidence.
