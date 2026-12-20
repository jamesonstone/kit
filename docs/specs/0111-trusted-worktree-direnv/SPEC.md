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
possible. Native direnv approval is path-specific and content-sensitive. Worktrees can share a small dotenv loader through those links.

## REQUIREMENTS

Scope trust to exact primary checkout paths, exact SHA-256 checksums, and
registered, attached Git worktrees. Never grant trust from repository
configuration, clear an explicit native deny, or grant approval to bytes
that did not match the operator's checksum.
Allow the runtime orchestrator to check a batch before it starts a workspace.

## ACCEPTED PLAN

Add a Kit config command that checks worktree targets against separately enrolled
user-local checksums, then grants native direnv approval where needed. Rungrid
calls that command before startup and override changes.

## DECISIONS

Store the policy separately from the merged project configuration so a branch
cannot enroll itself. Validate OS ownership and directory permissions before
reading it. Use the native approval store without changing direnv configuration.

## DISCOVERIES

Native `direnv allow` reopens the loader and can clear a deny, so it cannot
commit the bytes Kit inspected without a race. The version-gated direnv 2.37.1
adapter derives its exact worktree-path allow key from the same bytes as the
policy checksum. It never alters denial records. Legacy stores and unsupported
versions require manual approval. This depends on direnv's private store format;
direnv still enforces that record when loading.

## VALIDATION

Real direnv tests use a disposable approval store. A symlinked loader grants
permission at the selected worktree and loads through native `direnv exec`.
The tests reject a missing or changed loader, an unrelated or detached
checkout, an untrusted policy path, an unsupported version, and an explicit
native deny. Native direnv also blocks a later byte change. A real Rungrid fixture exercised the command before its
startup hook and through service launch.

## OUTCOME

The user-local policy and command are implemented and verified with disposable
worktree and loader fixtures. No runtime restart is part of Kit's approval
command.

## REPOSITORY MEMORY

Document the command and enrollment in the README and the shipped shell and
delivery rules.

## FOLLOW-UP: NATIVE SOURCE APPROVAL (GH-327)

An operator may opt a clone into `source-approved` instead of maintaining a
duplicate SHA-256 pin after each reviewed change. The authority is an explicit
native direnv approval record for the primary checkout's literal `.envrc` and
its current bytes. A whitelist, a worktree's own prior approval, or the symlink
alone provides no authority. Keep checksum pins as a separate option.

Only an attached, registered worktree directly linked to the primary loader
can use source approval. Compute the source key and destination key from the
same file read. Respect native denies for both paths and inherit no approval
for changed bytes until the operator approves that revision at the source.

Concurrent Kit source approvals in the same native store serialize publication,
final validation, and rollback. A rejected attempt cleans up only its own new
record; another Kit invocation cannot report success on that provisional record.
The lock coordinates both Kit approval modes on supported platforms, not
independent native direnv commands.

The path-specific native deny records are not removed or copied. A source deny
blocks later Kit preparation, including preparation of an already allowed
worktree. It does not retroactively revoke native worktree approval. Use native
`direnv deny <worktree>` to revoke a previously recorded approval.

The disposable 2.37.1 integration fixture tests two registered worktrees
(absolute and relative direct links), rejects whitelist-only approval and a
new source revision before native reapproval, and verifies both denial paths,
unrelated and detached targets, and preservation of a separate local loader.
