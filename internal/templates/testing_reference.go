package templates

import "strings"

// TestingReferencePath holds the project's own validation commands.
const TestingReferencePath = "docs/references/testing.md"

// TestingReference is the starter for TestingReferencePath.
var TestingReference = strings.ReplaceAll(referencesTesting, "Validation Map and Evidence sections", "VALIDATION and OUTCOME sections")

const referencesTesting = `# Testing Reference

## Purpose

- Record the project's durable commands, suites, environments, automation, and evidence expectations
- Follow ` + "`rules/testing-and-environment-validation.md`" + ` for the mandatory cross-project testing and production-safety contract
- Keep feature-specific testing details in the current feature's ` + "`SPEC.md`" + ` Validation Map and Evidence sections; legacy staged flows may still use ` + "`PLAN.md`" + ` or ` + "`TASKS.md`" + `

## Code-Level Validation

| Layer | Command | PR workflow or check | Required | Notes |
| --- | --- | --- | --- | --- |
| Project-specific | Document the canonical command | Document the GitHub Actions job | yes or no | Record fixtures, services, and scope |

## High-Level Suites

| Suite | Type | Environment | Command | Automation | Evidence |
| --- | --- | --- | --- | --- | --- |
| Project-specific | end-to-end or live-integration | local or production | Document the ordered invocation | PR, post-deploy, or manual fallback | ` + "`tmp/<UTC-date>/<test>/<run-number>/`" + ` |

## Environment Preflights

- Record the project command environment here, or link its existing environment reference; use .kit.yaml shell.command only for an explicit project invocation, otherwise resolve the current user environment
- Specify the working directory, supported shells/hosts or container, toolchain versions, approved activation procedure, and harmless shell/tool verification commands
- Record local versus CI differences and required variable names without values; resolve personal host configuration from each user's global instructions
- Document exact local topology, target identity, deployed-version checks, dependencies, and timeouts
- Document which environments are not applicable instead of creating artificial suites

## Credentials And Test Data

- List credential and secret names without values
- Document synthetic-data naming, rate and cost limits, cleanup, and retention
- Follow ` + "`rules/deletion-safety.md`" + ` for cleanup: default retained state to recoverable deletion and require exact post-outline manual confirmation before hard delete

## Evidence And Retention

- Keep ` + "`tmp/`" + ` ignored and record CI artifact locations and retention
- Keep ` + "`tests/RUN_STATUS.md`" + ` curated at meaningful validation milestones

## Automation And Fallbacks

- Map code-level checks to pull-request jobs and high-level suites to PR or post-deployment jobs when feasible
- Document ordered operator commands when safe automation is unavailable

## CI Performance

- Target PR wall-clock latency: record p50 and p95 targets (for example, p50 < 60s)
- Parallelism and sharding: document independent PR jobs, native parallel flags, and timing-based matrix sharding thresholds
- Caching and snapshots: record checkout depth, dependency/build/lint cache keys, and any DB snapshot strategy
- Runner sizing: record runner class, measured boot latency, and scaling tier
- Scope rules: keep 100% of unit tests running on code changes; list any diff- or path-scoped non-unit checks

## Known Gaps

- Record partial, blocked, skipped, and unavailable validation literally
`
