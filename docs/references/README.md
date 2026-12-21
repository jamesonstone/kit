# References

## Purpose

- This directory holds durable repo-local references that are broader than one feature
- `rules/<slug>.md` holds contextual rules shipped with the Kit binary; the universal contract's Contextual Rules section says when to read each one, and `kit rules list` is the live inventory
- `testing.md` records Kit's validation commands
- `../sops/README.md` introduces project-owned procedures at `docs/sops/<slug>/SOP.md`
- Link these files from feature front matter references when they materially shape work

## Ruleset Index

| Ruleset | Installed | Purpose |
| --- | --- | --- |
| `asd-ste100` | default | ASD-STE100 writing for agent explanations, with technical-content preservation and explicit style overrides. |
| `agent-team-orchestration` | default | Safe, integrated, truthfully reported delegation using the host's native subagents. |
| `architecture-diagrams` | default | Declarative architecture graphs rendered as static SVG with directional data-flow animation. |
| `aws-agent-toolkit-guidance` | default | Verified AWS identity, current AWS guidance and tools, and no secret exposure. |
| `backend-service-architecture` | default | Responsibility boundaries for routes, controllers, services, repositories, persistence adapters, and process shutdown. |
| `ci-outage` | default | Human-approved manual merge bypass, backed by full local validation on the exact head, when hosted CI cannot run because of an outage or billing. |
| `constitution-curation` | default | Evidence-based promotion of project-wide invariants. |
| `cross-repository-program-coordination` | default | One ledger and live-evidence reconciliation for multi-repository programs. |
| `deadline-mode` | default | Narrowed validation under an explicit user deadline without weakening safety. |
| `deletion-safety` | default | Recoverable soft delete by default and exact-target confirmation before hard delete. |
| `deployment-recovery` | default | Safe, bounded recovery of authorized releases and deployments through existing pipelines. |
| `delivery` | default | Worktree lanes, human-owned pull requests, attribution, and commit conventions. |
| `frontend-application-architecture` | default | Responsibility boundaries for frontend routes, state, data adapters, and UI. |
| `github-pr-merge` | default | Explicit bounded merge authority, and current `MERGE_READY` readiness. |
| `infrastructure-change-approval` | default | One outline and one approval per infrastructure batch; deletion always confirmed. |
| `local-runtime-lifecycle` | default | One local runtime per project: reuse or stop it before any start, restart only what changed, and open no terminal windows from agents. |
| `mint-deployment-lifecycle` | default | Repository-native Mint releases, environment policy, immutable promotion and recovery evidence. |
| `shell-environment` | default | Project and user shell initialization, portable environment references, safe probes, and explicit permission boundaries. |
| `slack-read-only` | default | Slack is read-only; every write needs explicit message-specific approval. |
| `standard-operating-procedures` | default | Project-owned repeatable procedures: creation, discovery, authorized execution, recovery, and maintenance. |
| `testing-and-environment-validation` | default | Code-level tests primary, honest results, safe browser and production validation. |
| `work-cleanup` | default | Quiet removal of completed, remote-restorable worktrees and merged branches, closing of finished issues and pull requests, and a fast-forward-only update of the primary checkout's default branch; never asks the human to approve a cleanup. |
| `context-evidence` | optional | Bounded context selection across all rules, source traceability, freshness, and recoverable handoffs. |
| `llms-txt` | optional | `/llms.txt` contract for public web and API surfaces. |
| `readme-header-tagline` | optional | Consistent top-level README identity and opening structure. |

Optional rules install only through `kit rules add`.

Use `kit rules add context-evidence` for the shared context-use discipline. It applies across rules and source investigations without changing the default contract or requiring a record for small tasks. Its inline outline and read-only source checks support handoffs; model-performance gains still require measurement.

`work-cleanup` runs automatically once clear evidence shows that work is complete and a remote can restore what it removes. It keeps everything else, reports it in one line, and never asks for approval.
