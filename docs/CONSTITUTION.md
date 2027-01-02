# CONSTITUTION

## PRINCIPLES

### Coding-Agent-First, Repository-Native

- Kit is a small, vendor-neutral harness for coding agents: a universal contract, contextual rules, project memory, and deterministic commands.
- Repository-local Markdown is authoritative. Machine-readable output is a deterministic view of that local evidence, not a second source of truth.
- Native agent planning owns research, clarification, design, and implementation planning. Kit supplies evidence and guardrails; it does not infer project truth or launch or supervise agents.
- Kit owns one canonical universal agent contract (`internal/templates/universal_contract.md`). Agent entry files render it deterministically inside a Kit-managed block; contextual rules load only when their trigger applies. Never restate universal rules in other Kit-owned documents.
- Agents use their host's native delegation. One primary agent owns integration and reporting, and reports distinguish actual separate agents from logical lanes and self-review.

### Evidence Before Mutation

- Inspect repository state, durable memory, work-lane ownership, and applicable safety rules before mutation.
- Delivery, merge, deployment, infrastructure, deletion, and authorship boundaries are defined once in the universal contract and its contextual rules.
- Validate findings against current source and current external state before acting.
- Preserve unrelated and project-owned changes. Fail closed when ownership, target identity, or mutation scope is ambiguous.

### Durable Repository Memory

- `docs/specs/<feature>/SPEC.md` preserves material feature rationale, accepted plans, discoveries, validation, outcomes, and superseded decisions.
- `docs/CONSTITUTION.md` contains current project-wide invariants, not feature inventories or transient plans.
- `docs/references/` contains reusable repository-wide practices and evidence indices.
- `docs/sops/<slug>/SOP.md` contains shared repeatable procedures. User-requested local procedures live under the primary checkout's Git-ignored `docs/sops/local/`. Agents create and perform procedures within existing authorization.
- Historical specifications remain historical evidence even when the commands or implementations they describe are retired.
- Code-and-test-sufficient changes may make a justified `Repository Memory: not required` decision.

### Small, Explicit Implementation

- Prefer the smallest complete, production-ready solution.
- Keep command handlers thin and put reusable policy, parsing, and deterministic behavior in internal packages.
- Keep target-aware worktree preparation internal to Kit; generic script distribution belongs outside Kit.
- Preserve simple data formats and bounded local state over opaque runtimes.

## CONSTRAINTS

### Kit-Managed Baseline Rules

<!-- BEGIN KIT-MANAGED BASELINE RULES -->
- Kit's universal agent rules live in the Kit-managed block of `AGENTS.md` (rendered identically into `CLAUDE.md` and `.github/copilot-instructions.md`), and contextual rules live in `docs/references/rules/`. This Constitution records project-specific invariants and does not restate them.
<!-- END KIT-MANAGED BASELINE RULES -->

### Supported Command Surface

- User-facing paths: `kit guide`, `kit init`, `kit profile guidance`, `kit spec`, `kit archive snapshot|finalize|read`, `kit inspect`, `kit rules add|list|view`, `kit check`, `kit reconcile`, `kit health`, `kit registry status`, `kit status`, `kit config check|set|worktree-env`, `kit aws verify`, `kit usage report|status|refresh|clear|enable|disable`, `kit upgrade`, `kit version`, and `kit completion`.
- A command exists only when it does deterministic work an agent cannot reproduce as safely or cheaply: bootstrap and managed-file convergence, validation, spec allocation, AWS identity verification, local guidance discovery, usage evidence, or a derived command-help guide. Kit adds no prompt wrappers, context routers, parallel or manually duplicated capability catalogs, or orchestration commands. `kit guide` derives command information from the live command tree and authoritative help, not a second capability catalog. `kit inspect` reports current local guidance and does not repair it.
- Removed command groups are absent, not hidden compatibility aliases.

### Rules, Initialization, Reconciliation, and Health

- Shared rules ship inside the released binary (`rules.go` embeds the top-level rule Markdown). Kit-only rules live under `docs/references/rules/project/`. Kit never fetches rules or instructions at runtime. Unmodified installed rules update on refresh, locally edited rules are preserved and reported, and optional rules install only through `kit rules add`.
- Retired rules stay listed in `pkg/cli/rules_retired.go` so historical references and legacy installs remain recognizable.
- `kit init` scaffolds the universal contract, the Constitution starter, `DESIGN.md`, `SECURITY.md`, `docs/references/testing.md`, `docs/sops/README.md`, the core rules, and the developer-experience starter files for a project that is not yet a Kit project, preserving existing files. The GitHub issue template is opt-in (`--issue-template` or `issues.issue_template: true`). Reconcile still updates a copy that exactly matches a shipped Kit issue template.
- Init and reconcile create the SOP guide only when missing and preserve existing guide content even with force. Project SOPs remain outside Kit-managed ownership.
- Explicit Kit profiles keep harness files outside commits. Checkout-local profiles use a Git-excluded worktree directory. External profiles use the user’s Kit data directory. The profile’s application card lives in the chosen storage. Repository policy and GitHub gates still apply. Archive a working spec under a verified repository identity, PR, and merge commit before removing its only working lane.
- Agent Skills require repository opt-in. Init and reconcile create a project-owned authoring guide only when missing and add relative links only at explicit discovery roots. Canonical bundles stay under `.agents/skills/`. Project checks validate their format and the host owns discovery and execution. Reconcile preserves occupied destinations and never prunes existing skill links.
- If a Kit change affects a command or workflow documented in a skill, update that skill in the same pull request. Point the skill to `kit guide` or the relevant canonical repository guidance.
- `internal/templates/universal_contract.md` is the single source of the agent contract; checked-in entry files must match it.
- `kit init` and `kit reconcile` converge every supported Kit generation on one structure (`instruction_scaffold_version` 4). Legacy generations (scaffold 1, 2, pre-contract 3, and the transitional contract release) are migration inputs only; Kit never generates them.
- Ownership of legacy files is decided by evidence, not filenames: installed registry state and `internal/legacy` fingerprints of every released Kit's generated output and rule history. Unedited Kit output is replaced or removed; edited, project, and ambiguous content is kept and reported.
- Migration removes a file only when it is exactly Kit-generated and tracked and unmodified in Git, so every removal is restorable; outside Git nothing is removed.
- `kit reconcile` applies migration by default. From the primary checkout it writes only to a linked `kit-reconcile` worktree; `--dry-run --diff` previews anywhere without writing.
- Kit's release workflows and new release scaffolds resolve the latest published stable Mint release at runtime. Init and reconcile refresh compatible existing Mint refs to the verified release, preserving tag versus full-SHA format. Custom refs and refs with incompatible or ambiguous action usage stay unchanged with a diagnostic. Lookup failures are explicit and dry runs write nothing. Kit does not manage an installed Mint executable.
- Kit scaffolds Mint files and additive workflow preparation with explicit placement in existing jobs. Existing Mint integration structure is preserved; Mint and the project own trigger, permission, publication and runtime policy.
- Command responsibilities do not overlap: `kit init` creates a project and refuses where `.kit.yaml` exists; `kit reconcile` is the only command that migrates or repairs an existing project; `kit health` is read-only diagnosis (pending reconcile changes plus the project check). `kit init --refresh` was removed because it duplicated reconcile without its primary-checkout safety.
- `.kit.yaml` `source_file_line_limit` makes a line limit a deterministic project invariant; Kit sets 300 for itself.

### Local Usage Telemetry

- Usage telemetry is local-only, best-effort, and enabled by default.
- Events contain only schema version, timestamp, normalized command path, Kit version, exit outcome, elapsed time, anonymized project identity, and interactivity.
- Never record arguments, command output, repository paths or names, file contents, environment values, secrets, or network identifiers.
- `kit inspect`, usage commands, `--help` lookups, unversioned development builds (no stamped version and no module version), test binaries, and processes with `KIT_USAGE_DISABLED=1` do not record.
- A global disable is absolute. A project may opt out but cannot override a global disable.
- Retain at most 365 days, 16 MiB total, and 2 MiB per JSONL shard. Maintenance prunes complete oldest shards rather than partially truncating one.
- `kit usage refresh`, `clear`, `enable`, and `disable` are the only maintenance and control surfaces for usage data.

### Repository Memory Lifecycle

- Create or adopt a living V3 feature spec before source edits when consequential rationale would otherwise be lost.
- Keep accepted decisions and discoveries current while implementing.
- Reconcile validation results and the actual integrated outcome before completion.
- After validation, curate durable project-wide truth through `docs/references/rules/constitution-curation.md`.
- Do not mechanically rewrite historical specifications to match current command names.

### Testing and Source Size

- Kit's validation commands live in `docs/references/testing.md`; pull-request CI runs parallel `lint` (formatting and `golangci-lint`), `test`, and `project-check` (build and `kit check --project`) jobs with explicit `timeout-minutes`.
- `kit check --project` enforces `.github/workflows/` hygiene: `concurrency.cancel-in-progress: true` on pull-request workflows and explicit `timeout-minutes` on executable jobs, plus non-blocking advisories for PR `fetch-depth: 0` and single-job sequential check stacking.
- Handwritten Go source and test files stay at 300 physical lines or less (enforced by `kit check --project`).
- Run formatting, vetting, complete Go tests, race tests, linting, binary builds, release packaging, security checks, self-host validation, and affected source-size audits for a major release.

### Delivery and Release

- Release quality gates run before tag creation. Mint owns immutable tag and
  GitHub Release state; Kit retains exact version selection, GoReleaser builds
  and checksums, and idempotent artifact upload.
- Release verification must tie the exact merged source to the tag, hosted
  workflow, GitHub Release, artifacts, checksums, and installed binary; none of
  those claims is inferred from a merge or local build.

## CHANGE CLASSIFICATION

### Feature Work

- Use when product behavior, architecture, public interfaces, or material rationale changes.
- Native plan, inspect relevant code and repository memory, create or adopt the living spec, implement, validate, curate memory, and deliver.

### Ad Hoc Maintenance

- Use for genuinely small fixes, security reviews, refactors, dependency updates, and mechanical maintenance whose complete durable truth is in code and tests.
- Understand, implement, validate, and report the justified repository-memory disposition.
- If the work changes consequential rationale or an existing feature contract, adopt the relevant spec instead.

## NON-GOALS

- Kit does not choose models, prescribe a planning or delegation lifecycle, launch coding agents, supervise agent processes, or replace native agent planning.
- Kit does not fetch rules, instructions, or evidence from the network at runtime.
- Kit does not treat generated JSON, telemetry, prompts, or agent transcripts as canonical repository memory.
- Kit does not preserve every historical CLI path across major releases.
- Kit does not keep legacy generators, legacy audits, or compatibility frameworks beyond the migration decoder.
- Kit does not execute pull-request merges or silently overwrite project-owned content; coding agents may merge only under the exact active authorization contract.

## DEFINITIONS

- **Universal contract** — Kit's single canonical agent contract, rendered into the Kit-managed block of each agent entry file.
- **Contextual rule** — a ruleset under `docs/references/rules/` that an agent reads only when the contract's trigger for it applies.
- **Ruleset** — a durable Markdown policy artifact managed through the rules registry.
- **Living spec** — a V3 `SPEC.md` maintained from accepted planning through actual outcome and repository-memory disposition.
- **Project-owned content** — repository material outside a bounded Kit-managed section or artifact contract.
- **Usage telemetry** — bounded local aggregateable command events with no arguments, content, secrets, or network transport.
- **Weekly health boundary** — the existing scheduled maintenance interface whose behavior remains stable while adding one overall usage analysis.
