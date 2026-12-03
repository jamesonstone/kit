---
kind: ruleset
slug: ci-performance
description: Keeps pull-request CI pipelines fast through parallel jobs, safe caching, right-sized runners, and waste elimination without skipping unit tests.
status: active
registry_scope: downstream
applies_to:
  - ci
  - github-actions
  - testing
  - performance
  - workflow
read_policy_default: conditional
---

# Ruleset: ci-performance

## Purpose

- Keep pull-request CI wall-clock latency low and flat as test suites and repositories grow.
- Eliminate wasted runner time and hanging jobs without sacrificing unit-test completeness or trust boundaries.

## Applies When

- Authoring, reviewing, auditing, or optimizing CI/CD workflows, test runner configuration, caching, or runner sizing.

## Rules

### Parallelism

- Run independent checks (for example, format, lint, typecheck, unit tests, integration tests, build, and static security scans) as separate parallel jobs. Use `needs:` only when a job consumes an upstream artifact or gates an irreversible side effect.
- Balance job splitting against runner startup overhead. Do not split a check whose runtime is shorter than runner boot time (typically 15 to 20 seconds) unless splitting unblocks faster feedback or avoids a heavy toolchain setup.
- Use language-native parallel test execution first. When a test job exceeds its target wall-clock budget (for example, p50 above 60 to 90 seconds), shard across matrix runners using historical per-test durations (Longest Processing Time) with deterministic hash partitioning for new or untimed tests.
- When the runtime supports it, pre-initialize shared test application state once and fork worker processes instead of cold-booting per worker.

### Caching And Snapshots

- Default pull-request checkouts to shallow history (`fetch-depth: 1`). Request full history (`fetch-depth: 0`) only in jobs that require commit or tag graphs, such as releases, changelogs, or merge-base diffs.
- Cache dependency stores, compiler build caches, and linter caches keyed on lockfiles and toolchain versions.
- For database-backed suites, prefer pre-baked schema snapshots or base images with incremental PR migrations and squashed baseline migrations over rebuilding schemas from scratch on every run. Prefer transactional rollback or `flush` over full `commit` in test fixtures when behavior permits.
- Isolate untrusted pull-request caches from trusted release and deployment caches (see `mint-deployment-lifecycle`).

### Hardware And Runner Sizing

- Measure runner queue and startup time separately from step execution time. Right-size runners from measured boot-plus-run profiles rather than assuming a single larger VM is faster; two medium runners often beat one oversized runner with slow provisioning.
- Treat persistent runner volumes, local git mirrors, pre-baked container data roots, and fast-boot third-party runners as an explicit scaling tier once standard hosted runners hit their latency ceiling.

### Elimination And Workflow Hygiene

- Every pull-request workflow must configure `concurrency` with `cancel-in-progress: true` (or an expression that cancels superseded pull-request runs) so stale pushes stop consuming runners.
- Every executable workflow job must set an explicit `timeout-minutes` bounded to its expected runtime (for example, 5 to 15 minutes) to prevent multi-hour hangs.
- Never use predictive or speculative test selection to skip unit tests. Always run the full unit test suite on code changes.
- Scope expensive non-unit checks to affected paths or diffs when sound (for example, migration checks on schema diffs, SAST on changed files, or docs-only skips only when docs are not embedded or compiled into tested artifacts).
- Remove duplicate checks across tools (for example, standalone `go vet` when `golangci-lint` already runs `govet`).
- Prefer fast native tools when adopting or replacing toolchains (for example, `uv`, `ruff`, `ty`, `oxlint`, `oxfmt`, `bun`, `cargo nextest`).
- Strip test-run overhead in CI: disable telemetry, analytics, update checks, and unused test plugins (`CI=true`, `DO_NOT_TRACK=1`), defer heavy route or schema compilation where safe, avoid verbose per-test output on passing runs, and keep cleanup off the critical path of status reporting.

### Budgets And Measurement

- Record target p50/p95 PR CI duration, sharding strategy, cache keys, and runner sizing in `docs/references/testing.md`.
- Profile and fix outlier slow tests promptly so CI duration stays flat as the test count rises.
