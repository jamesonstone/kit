---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "validate"
feature:
  id: "0111"
  slug: "trusted-worktree-direnv"
  dir: "0111-trusted-worktree-direnv"
---
# SPEC

## PURPOSE

Let an operator authorize a reviewed direnv loader once per local clone and start
successive writable worktrees without approving the same file again.

## CONTEXT

Worktree setup preserves real files and links the primary checkout's loader when
possible. Native direnv approval is path-specific and content-sensitive. The
LabCore worktrees use the same small dotenv loader through those links.

## REQUIREMENTS

Scope trust to exact primary checkout paths, exact SHA-256 checksums, and
registered, attached Git worktrees. Never grant trust from repository
configuration, clear an explicit native deny, or approve a changed loader.
Allow the runtime orchestrator to check a batch before it starts a workspace.

## ACCEPTED PLAN

Add a Kit config command that checks worktree targets against separately enrolled
user-local checksums, then grants native direnv approval where needed. Rungrid
calls that command before startup and override changes.

## DECISIONS

Store the policy separately from the merged project configuration so a branch
cannot enroll itself. Keep direnv responsible for recording the approval.

## DISCOVERIES

Pass the physical worktree directory to direnv. Passing a symlinked
`.envrc` filename can resolve to the file in the primary checkout and approve
the primary path instead.

## VALIDATION

Real direnv tests use a disposable approval store. A symlinked loader grants
permission at the selected worktree and loads through native `direnv exec`.
The tests reject a checksum change, an unrelated or detached checkout, and an
explicit native deny. A real Rungrid fixture exercised the command before its
startup hook and through service launch.

## OUTCOME

The user-local policy and command are implemented. The two LabCore loaders
share the reviewed dotenv-only checksum. No runtime restart is part of Kit's
approval command.

## REPOSITORY MEMORY

Document the command and enrollment in the README and the shipped shell and
delivery rules.
