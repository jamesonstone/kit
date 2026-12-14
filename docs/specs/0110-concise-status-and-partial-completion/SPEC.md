---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "deliver"
feature:
  id: "0110"
  slug: "concise-status-and-partial-completion"
  dir: "0110-concise-status-and-partial-completion"
---
# SPEC

## PURPOSE

Keep routine status messages brief and give agents an explicit way to finish the available work when a blocker affects only part of the requested outcome.

## CONTEXT

- [Kit issue #323](https://github.com/jamesonstone/kit/issues/323) follows the [GPT-6.3 prompting guidance](https://developers.openai.com/api/docs/guides/latest-model?model=gpt-6.3-astra#prompting-best-practices).
- The universal contract routes all agent prose to the ASD-STE100 default. The rule and curated fixtures already preserve evidence, uncertainty, and technical literals.
- Delivery records acceptance criteria in `Verified when`. The contract already calls for bounded recovery and truthful completion reporting.

## REQUIREMENTS

- Routine progress updates and brief status replies can use concise plain prose. Deliverable formats, evidence, and approval requirements still apply. The user or host sets the update cadence.
- Keep the ASD-STE100 default for other responses, including formal plans, review findings, and completion reports. Keep the existing user-requested style override.
- Complete unaffected work within scope and identify each unmet or unverified acceptance criterion and its blocker. Obtain approval before substituting a different deliverable.
- Document a manual native-host comparison for material instruction changes. Keep provider settings, CLI commands, and CI workflow behavior outside this change.

## ACCEPTED PLAN

1. Update the canonical writing rule and contract. Sync their distributed copies and applicable repository metadata.
2. Add a comparison procedure to Kit's testing reference. Run bounded native-host samples and the local checks.
3. Obtain a fresh-context review, open the Kit PR and its companion research PR, and review incoming feedback before requesting merge approval.

## DECISIONS

- Keep writing scope and cadence in the writing rule. Keep recovery scope and substitution approval in the universal contract.
- Compare changes in the native host for behavioral evidence. Keep hermetic Go checks for distribution and protected content.

## DISCOVERIES

The initial samples all sent a one-line reply, skipped an unchanged wait, reported a reproducible failure, delivered a partial handoff with the blocker, and corrected a claim about a pending check. When the requested signed PDF was unavailable, both sessions reported the verified PASS for 18 records and explained why the PDF was missing. The session with the revised recovery wording also asked permission to provide the unsigned alternative. Neither session supplied the substitute.

## VALIDATION

- `gofmt -l .`, `make vet`, `make lint`, `go test ./...`, `make build`, and `git diff --check` passed.
- The built binary's `kit check --project` passed with the existing advisory for the retired references index.
- Fresh `kit init` and scoped `kit reconcile` from the preceding installation each produced the exact writing rule and all three managed contract blocks in temporary projects. The existing test for preserving a customized rule also passed.
- Fresh native subagent sessions used the same inherited model and reasoning settings with tool-free, synthetic briefings. The baseline and one changed rule at a time answered the same cases. The separate substitution pair used the original and revised recovery wording with identical observations. Exact provider settings, live tool behavior, and general performance remain unverified.

## OUTCOME

The writing exception and bounded recovery guidance are implemented. Kit's testing reference records the comparison procedure. Merge is pending human approval.

## REPOSITORY MEMORY

The universal contract and writing rule own the behavior. The testing reference owns the comparison procedure. This spec preserves the decision and observed results.
