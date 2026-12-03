---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "deliver"
feature:
  id: "0108"
  slug: "ci-performance"
  dir: "0108-ci-performance"
---
# SPEC

## PURPOSE

Make fast, low-waste CI/CD the default across Kit-managed repositories through a contextual CI performance rule, deterministic workflow hygiene enforcement in `kit check --project`, updated starter templates and `kit init` guidance, and parallelized Kit CI workflows.

## CONTEXT

Kit GH-313. Inspired by Moab's subminute CI architecture (parallelism, caching, runner sizing, and waste elimination without skipping unit tests). Previously, Kit had no CI performance rule, no workflow hygiene audit in `kit check --project`, no `timeout-minutes` in its shipped workflow templates (`auto-assign.yml` and `mint-release.yaml`), no CI performance budget section in `docs/references/testing.md`, and a single serialized `go` job in `.github/workflows/ci.yml`.

## REQUIREMENTS

- Ship a downstream embedded contextual rule `docs/references/rules/ci-performance.md` routed from `internal/templates/universal_contract.md` and cross-referenced from `docs/references/rules/testing-and-environment-validation.md`.
- Add deterministic `.github/workflows/*.y*ml` hygiene auditing to `buildReconcileReport` (`kit check --project`, `kit health`, `kit reconcile`):
  - Block when a `pull_request` workflow lacks `concurrency.cancel-in-progress: true` (or an expression) or when any non-reusable-caller job omits `timeout-minutes` (or sets it `<= 0`).
  - Emit non-blocking advisories when a `pull_request` workflow uses `actions/checkout` with `fetch-depth: 0` or stacks 4 or more non-setup check steps sequentially in a single job.
- Add `timeout-minutes` to Kit's shipped workflow templates (`auto-assign.yml` and `mint-release.yaml`).
- Add a `## CI Performance` section to the `docs/references/testing.md` starter and instruct `kit init` agents to verify or scaffold fast parallel PR CI.
- Parallelize Kit's own `.github/workflows/ci.yml` into `lint`, `test`, and `project-check` jobs with explicit `timeout-minutes`, drop redundant `make vet` from CI, and add `timeout-minutes` to Kit's release and auto-assign workflows.
- Keep all handwritten Go source and test files at 300 physical lines or less and open the companion research post PR in `jamesonstone/jamesonstone.github.io`.

## ACCEPTED PLAN

1. Author `docs/references/rules/ci-performance.md`, route it from `internal/templates/universal_contract.md`, and cross-reference it from `docs/references/rules/testing-and-environment-validation.md`.
2. Implement `pkg/cli/reconcile_workflow_audit.go` and hook it into `buildReconcileReport`, with comprehensive tests in `pkg/cli/reconcile_workflow_audit_test.go`.
3. Update `internal/templates/github_workflows.go`, `pkg/cli/mint_pipeline_render.go`, `internal/templates/testing_reference.go`, and `pkg/cli/init_config.go` with tests.
4. Parallelize `.github/workflows/ci.yml`, add `timeout-minutes` to `.github/workflows/release-tag-main.yml` and `.github/workflows/release-publish.yml`, reconcile Kit's own managed files, and update `docs/references/testing.md` and `docs/CONSTITUTION.md`.
5. Run full validation, fresh-context diff review, open the Kit PR and companion research note PR in `jamesonstone/jamesonstone.github.io`.

## DECISIONS

- **Dedicated contextual rule (`ci-performance.md`) over expanding the universal contract**: Preserves the 1700-word budget and pointer-loaded architecture of `internal/templates/universal_contract.md`, loading CI optimization rules only when authoring, auditing, or optimizing workflows and runners.
- **Agent-instantiated PR CI over hard-coded language YAML generators**: Honors Kit's vendor- and language-neutral Constitution while still enforcing concrete hygiene invariants deterministically in `kit check --project`.
- **Blocking vs non-blocking workflow audit split**: Missing `timeout-minutes` on executable jobs and missing `concurrency.cancel-in-progress` on `pull_request` workflows are unambiguous hygiene bugs and block `kit check --project`. Full-history PR checkouts (`fetch-depth: 0`) and single-job sequential check stacking are non-blocking advisories because some PR workflows legitimately need full git history or intentionally batch tiny checks to avoid runner boot overhead.
- **Reusable workflow caller jobs excluded from `timeout-minutes` check**: GitHub Actions rejects `timeout-minutes` on jobs that invoke reusable workflows via `uses:`, so the audit skips caller jobs.
- **Never skip unit tests with predictive selection**: Encoded as a strict invariant in `ci-performance.md`; path/diff scoping applies only to non-unit checks or truly unembedded paths.
- **Keep `docs/references/rules/*.md` in Kit's test trigger scope**: Because `rules.go` embeds `docs/references/rules/*.md` into the Go binary, rule edits must continue running `test` and `project-check`.

## DISCOVERIES

Fresh-context review of commit `d8afac7` caught three workflow-audit edge cases before opening the PR: GitHub Actions accepts fractional `timeout-minutes` (fixed by parsing floats instead of integers), reusable workflow caller jobs (`uses:`) support job-level `concurrency` even though they forbid `timeout-minutes`, and PR teardown workflows scoped strictly to `pull_request: types: [closed]` should not be forced to cancel in-progress runs. Also hardened `.github` symlink checks and `ReadDir` error reporting.

## VALIDATION

- `gofmt -l .`: clean (no output).
- `make vet`: passed.
- `make lint` (`golangci-lint run ./...`): 0 issues.
- `go test -count=1 ./...`: all packages passed (`pkg/cli` 43.96s, `internal/*` all green), including `TestAuditCIWorkflows*`, `TestCIPerformanceInstallsByDefaultAcrossGenerations`, `TestShippedRulesKeepTheirInvariants`, `TestUniversalContract*`, `TestMintReleasePipelineTrustAndPermissions`, and `TestTestingReferenceIncludesCIPerformanceBudget`.
- `make build`: clean build of `./bin/kit`.
- `KIT_USAGE_DISABLED=1 ./bin/kit check --project`: passed (0 errors, 0 blocking warnings, 0 source-file-size violations, 0 workflow hygiene violations).
- `KIT_USAGE_DISABLED=1 ./bin/kit check 0108-ci-performance`: passed.
- `actionlint`: passed with 0 issues across all `.github/workflows/*.yml`.
- Hosted PR CI execution on GitHub Actions will be verified after opening the pull request.

## OUTCOME

Shipped the downstream `ci-performance` contextual rule, universal contract routing, deterministic `.github/workflows/` hygiene auditing in `kit check --project`, `timeout-minutes` on shipped workflow templates (`auto-assign.yml` and `mint-release.yaml`), a `## CI Performance` budget section in the `testing.md` starter, updated `kit init` prompt guidance, and parallelized `.github/workflows/ci.yml` (`lint`, `test`, `project-check`) with explicit timeouts across Kit's own workflows.

## REPOSITORY MEMORY

- Created `docs/specs/0108-ci-performance/SPEC.md` for feature rationale and audit severity decisions.
- Added `docs/references/rules/ci-performance.md` and routed it from `internal/templates/universal_contract.md`.
- Updated `docs/references/rules/testing-and-environment-validation.md`, `docs/references/testing.md`, and `docs/CONSTITUTION.md`.
