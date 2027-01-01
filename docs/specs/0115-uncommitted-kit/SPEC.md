---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "complete"
feature:
  id: "0115"
  slug: "uncommitted-kit"
  dir: "0115-uncommitted-kit"
---
# SPEC

## PURPOSE

Let repositories use Kit’s full agent contract, rules, and spec-driven workflow with zero Kit files in tracked commits or pull request diffs. Preserve completed specs in a readable, same-machine archive.

## CONTEXT

[GH-339](https://github.com/jamesonstone/kit/issues/339) tracks the [approved plan](https://chatgpt.com/space/page_994b0b14d07c8191bfce8ae945b039fe). Existing Kit project discovery depends on a project-local `.kit.yaml`. Uncommitted files are not inherited by linked worktrees. Hosted runners need trusted inputs of their own.

## REQUIREMENTS

- Preserve repository-native Kit behavior for projects that do not opt in.
- Explicit opt-in defaults to checkout-local Kit storage, with an explicit external mode. External mode keeps guidance, configuration, active specs, and archives out of the target checkout.
- Keep canonical guidance and contextual rules authoritative. In both modes store the application card in the selected Kit storage and apply the same evidence requirements.
- Resolve one stable project identity and separate active work by lane. Retrieve an archived spec by PR or authoritative merge commit from a fresh worktree on the same machine.
- Preserve repository policy and GitHub gates. Use only existing approved hosted CI. Organization-hosted parity is a separate verification boundary.
- Verify both modes in separate private synthetic GitHub repositories under the human’s personal account.

## ACCEPTED PLAN

Resolve the opted-in checkout and its GitHub identity. Give Kit commands separate paths for project artifacts and source evidence. Keep the artifact root in a local Git exclusion or the user’s Kit data directory. Provide an explicit native-agent loading path. Bind reviewable snapshots to verified GitHub PR heads and archive on confirmed merge. Verify the archive before lane cleanup. Validate unchanged defaults and run the real pilot PR and merge lifecycle for each mode.

## DECISIONS

- Keep one archive per verified GitHub repository on this machine. Separate concurrent working specs by worktree lane.
- The opt-in profile explicitly selects the application card’s location. The tracked README retains its existing policy.
- The personal pilots prove local behavior and real remote merge evidence. Organization-hosted CI parity requires verification on an approved integration.

## DISCOVERIES

- Shared guidance and project settings live in the primary checkout’s excluded profile directory or in the external project directory. Working specs use separate directories for each branch and worktree, with a shared sequence.
- The canonical rule text is delivered with explicit profile path bindings. The selected profile holds the application card. A tracked application-card workflow requires review during enrollment.
- The profile uses verified GitHub.com repository identity. It reuses registrations across linked worktrees and verifies a changed origin before reusing its project namespace. Explicit storage mode changes require separate migration.

## VALIDATION

- Ran both personal GitHub pilots and repeated the acceptance flow after separating shared guidance from lane drafts. Each used two concurrently registered worktrees. A shared card edit was visible in both lanes, while feature numbers and spec files remained distinct. Synthetic tests and local Kit project checks passed.
- Verified each remote PR file list, staged allowlist, and merged tree against the expected product files. After the exact PR head was snapshotted and GitHub confirmed the squash merge, both lookup paths returned byte-identical Markdown from fresh detached worktrees.
- Verified explicit profile guidance consumption in fresh read-only Codex sessions. Native automatic discovery was outside the test.
- Compared ordinary init dry-run output against the v3.0.78 source build with unrelated profiles registered. The output matched byte for byte. Ran the repository Go suite, focused profile/archive race tests, vet, lint, project validation, and a Windows amd64 cross-build.
- No hosted checks were reported for the two private synthetic repositories. Organization-hosted CI parity remains unverified.

## OUTCOME

Opt-in checkout-local and external profiles keep Kit artifacts out of Git. GitHub-confirmed merges produce a readable same-machine archive. The normal project path continues to use tracked repository guidance and the existing CLI behavior. The change and companion article are delivered for review.

## REPOSITORY MEMORY

This spec records the product and verification decisions. Update configuration guidance, the README application card, and the Constitution with implemented behavior.
