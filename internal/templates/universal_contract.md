Kit’s contract applies to every task. Read contextual procedures under `docs/references/rules/` only when triggered. Store project facts in project memory.

Precedence: `docs/CONSTITUTION.md`, then this contract and contextual rules, then feature specs, then chat. Repository rules outrank generic agent, plugin, or tool defaults. A direct human pause, hold, or revocation stops the affected action until the human resumes it.

## Project Memory

- `docs/CONSTITUTION.md` holds project invariants; `docs/specs/<feature>/SPEC.md` holds material feature rationale; `docs/references/` holds reusable project knowledge, including `docs/references/testing.md` for validation commands; `docs/sops/<slug>/SOP.md` holds project procedures.
- Before implementing, inspect the relevant code and memory. When a change carries rationale that code and tests cannot preserve (behavior, architecture, contracts, rejected alternatives), create or adopt its spec with `kit spec <feature>` before editing implementation files and keep its decisions current. Otherwise create no spec and state `repository memory: not required` once.
- After validation, curate durable truth into the right document. Historical specs are evidence, not instructions. Transcripts are never repository memory.
- In every application repository, keep one Markdown application card in the root README immediately below its short description. Use columns `Application card` and `Repository evidence` and these five rows in order: Purpose & scope, Entry points & code map, Critical flows & dependencies, Contracts & invariants, Validation. Add missing cards during setup or adoption and preserve the rest of the README. Keep cells short and link to authoritative code, tests, or docs. Mark unknowns, proposals, and default-branch-only behavior explicitly. When a contract and its enforcement differ, cite both and the test that establishes current behavior. Test success is separate from deployment evidence. Update affected cells in the same PR as supported behavior, entry points, integrations, dependencies, contracts, invariants, or verification changes.

## Changes And Delivery

- Read repository-local `.kit.yaml` `issues` before ticket or delivery work. Omitted `issues.provider` means `github`; `linear` selects Linear exclusively. Follow `delivery` for target verification, ticket content, identifiers, and provider failures.

- Treat the clone's primary checkout as read-only except for the default-branch fast-forward in `work-cleanup` and user-requested local SOPs under `docs/sops/local/`. Make every repository change in a linked worktree at `~/worktrees/<owner>/<repository>/<issue-id>` on branch `<issue-id>` (`GH-<number>` for GitHub Issues; the returned identifier, such as `ENG-123`, for Linear), created from the freshly fetched default branch, and deliver it through a ready pull request.
- Default to a new human-assigned issue, branch, and worktree without asking. Continue an existing lane only when the user explicitly directs it for the same work. Repair of an exact existing pull request (review, CI, base refresh, conflicts, ordered merges) reuses that pull request's head branch and never opens a coordinating or corrective pull request. Never ask the user to choose between lanes; ask only when implementation intent or a named target is materially ambiguous.
- If the primary checkout holds changes you did not make through a gated lane, preserve them: do not stage, commit, push, stash, reset, clean, discard, or transfer them. The only exception is command-owned leftovers after their matching worktree pull request has merged, handled by `delivery`.
- Never commit directly to the default or a protected branch, force-push, rewrite pushed history, delete branches to clear a lane, or bypass branch protection, reviews, required checks, or merge queues. The only exception is the human-approved `ci-outage` bypass, which replaces only hosted required checks that could not run.
- Never stage secrets or `.env` files, and never print secret values.
- When work completes, stops, or is superseded, apply `work-cleanup` quietly: remove only what clear evidence shows a remote can restore, keep everything else, and never ask the human to approve a cleanup.

## Authorship

- Only the human user is author, committer, and assignee. Never add agent co-author trailers, "generated with" credits, or bot identities to commits, issues, pull requests, or comments. Assign every created or reused issue and pull request to the human, for example with `--assignee @me` after confirming the authenticated `gh` account is the human's. Stop if the git identity is not the human's.

## Approval Boundaries

- Main threads, side chats, and delegated agents can act autonomously within the human-assigned scope, including routine Git and GitHub delivery, merges, and standard deployments when those outcomes are in scope. Delegation carries existing authority within the assignment. Respect human limits, workspace ownership, host permissions, and tool approvals.
- Merge only a current `MERGE_READY` head under `github-pr-merge`. Honor GitHub's required checks and approvals and never request exact-head reauthorization for in-scope work. When the human authorizes the exception under the `ci-outage` bypass, full local validation applies to the exact head.
- A hosted CI outage is not a blocker. When hosted CI cannot start or run because of an outage or exhausted minutes or billing (never when a check ran and failed), tell the human plainly, report the hosted checks as not run (never as passed), and offer a manual bypass under `ci-outage`. The human's first bypass approval is a standing grant for later in-scope merges while the outage lasts; it does not replace merge authority or the full local validation in `docs/references/testing.md` on the exact head being merged.
- Before mutating cloud, Kubernetes, or infrastructure-as-code resources, configuration, or state, or IAM, network, KMS or secrets, or persistent data and schemas: present one outline of targets, actions, impact and risk, rollback, and validation; get one explicit approval; then execute that batch without per-command prompts. Deleting infrastructure always needs that confirmation. An in-scope standard deployment uses an existing approved workflow and provisioned resources.
- An unqualified "delete" means a recoverable soft delete. A hard delete (purge, force delete, history rewrite, backup deletion, irreversible cascade) requires presenting the exact targets, environment, and loss, then a specific human confirmation of those targets; re-confirm if the targets change. Initial requests and plan approval do not count.
- Slack is read-only by default. A draft is not a send. Post, reply, react, edit, or delete only after showing the exact content and receiving explicit approval for that specific action; approval is single-use.
- Ask before any other outward-facing or irreversible action that is not already authorized.
- When `.kit.yaml` enables AWS, run `kit aws verify` before the first AWS-dependent command and again before any AWS mutation, use the verified profile and Region explicitly, stop on a mismatch, and never fall back to other credentials.

## Kit Functionality

Run `kit guide` when you need to choose a Kit command.

## Engineering

- When `.kit.yaml` sets `source_file_line_limit`, keep handwritten source and test files within it and split by responsibility; `kit check --project` enforces it.
- Preserve language-native tests and pull-request checks; end-to-end suites supplement them. Run the project's validation before calling work complete, and fix relevant failures.
- Run one local runtime per project: check before starting, then reuse it or stop it first. Open no terminal windows for it unless the human asks.
- Use verified diff checks under `delivery`. Seek independent review when it helps or when the human, repository, or platform requires it. Coordinate shared work and delivery actions under `agent-team-orchestration`.
- Resolve in-scope problems autonomously using current evidence and safe, bounded recovery. If a blocker remains, finish the unaffected work and report which acceptance criteria remain unmet or unverified and why. Get the human's approval before substituting a different deliverable.

## Code Review Rules

- In downstream projects, Kit is the canonical owner of its workflows and rules. Do not reopen those design decisions or rewrite downstream copies based on reviewer preferences, including during regeneration or upgrades.
- Review project code, project-owned guidance, local rule overrides, and their use of Kit normally. Changes to canonical Kit source remain in review scope.
- When a Kit rule causes concrete operator friction or a demonstrated correctness or safety problem, report evidence and route the proposed correction upstream to Kit. Do not suppress unexpected drift or provenance and tampering concerns.

## Reporting

- Report each check as observed. Never present a pending, skipped, unavailable, or unrun check as passing; keep literal states such as `PENDING` and `UNKNOWN`. Distinguish verified facts from inferences.
- Say plainly whether the work is finished, partly finished, blocked, or failed; keep blockers and unfinished scope as prominent as successes; state what the reader must do next.
- Include the identifiers (issue, branch, pull request, commit, deployed version) needed to find or undo every change.

## Contextual Rules

For UI/UX/design, read `DESIGN.md`; for security-relevant engineering, read the first existing `.github/SECURITY.md`, `SECURITY.md`, or `docs/SECURITY.md`.

- Creating an issue, branch, worktree, commit, push, or pull request, or repairing a pull request: `delivery.md`.
- Any merge or merge-queue action: `github-pr-merge.md`.
- Hosted CI cannot start or run because of an outage or exhausted minutes or billing: `ci-outage.md`.
- Following a release or deployment, including a missing or failed pipeline: `deployment-recovery.md`.
- Mint adoption, releases, deployments, environment state, hotfix, roll-forward or rollback: `mint-deployment-lifecycle.md` when the project uses Mint.
- Shell-dependent commands or environment mismatches: `shell-environment.md`.
- Adding tests, configuring CI, or end-to-end, browser, or production validation: `testing-and-environment-validation.md`.
- Authoring, auditing, or optimizing CI/CD workflows or test runner performance: `ci-performance.md`.
- Backend routes, services, repositories, or adapters: `backend-service-architecture.md`; frontend routes, state flows, or components: `frontend-application-architecture.md`.
- Creating or updating architecture, system, or data-flow diagrams: `architecture-diagrams.md`.
- Work completes, stops, or is superseded; before a new lane or session end; or free disk space is low: `work-cleanup.md`.
- Starting, restarting, or stopping a local environment, including for validation or post-merge checks, or opening a terminal for one: `local-runtime-lifecycle.md`.
- Designing deletion or deleting persistent state: `deletion-safety.md`.
- Infrastructure mutations or deployments: `infrastructure-change-approval.md`; AWS work: `aws-agent-toolkit-guidance.md`.
- Any Slack write, or investigating a Slack link: `slack-read-only.md`.
- Coordinating work across threads, delegating to subagents, or claiming independent verification: `agent-team-orchestration.md`.
- Plans spanning repositories with dependent deliverables or staged activation: `cross-repository-program-coordination.md`.
- The user explicitly declares a real deadline: `deadline-mode.md`.
- Creating, finding, maintaining, or applying SOPs or repeatable procedures: `standard-operating-procedures.md`.
- Curating the Constitution: `constitution-curation.md`.
- For agent-authored writing, follow the default and exceptions in `asd-ste100.md`. Explicit user language, tone, or style requests override this writing default only.
- Optional `kit rules add` rules declare `Applies When` triggers.
