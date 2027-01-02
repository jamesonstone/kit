# Testing Reference

## Purpose

- Record Kit's durable validation commands, automation, and evidence expectations
- Follow `rules/testing-and-environment-validation.md` for the cross-project testing contract
- Keep feature-specific testing details in the current feature's `SPEC.md` VALIDATION and OUTCOME sections

## Code-Level Validation

| Layer | Command | PR workflow or check | Required | Notes |
| --- | --- | --- | --- | --- |
| Formatting | `gofmt -l .` (must print nothing) | `CI / lint` | yes | Fix with `make fmt` |
| Static analysis | `make vet` (local) and `make lint` (`golangci-lint run ./...`) | `CI / lint` | yes | `golangci-lint` covers `govet`; no repository `.golangci` config, defaults apply |
| Unit and integration | `go test ./...` (`make test` for verbose local runs) | `CI / test` | yes | Hermetic; tests use temp dirs, git fixtures, and stubbed registry/GitHub access |
| Build | `make build` | `CI / project-check`, local `.githooks/pre-commit` | yes | Hook enabled with `make install-git-hooks` |
| Release workflow contract | `go test ./internal/releaseworkflow` | included in `CI / test` | yes | Guards release scripts, workflows, and the v3 module path |
| Mint scaffolding | `go test ./pkg/cli -run "Test.*Mint" -count=1` | included in `CI / test` | yes | release selection, renderer inputs, opt-in init/reconcile, preservation, dry-run and link handling |
| Agent Skills | `go test ./internal/agentskills` and `go test ./internal/config ./pkg/cli -run AgentSkill -count=1` | included in `CI / test` | yes | Hermetic fixtures cover configuration, format, preview, portable links, containment, and preservation. |
| Local Kit profiles | `go test ./internal/projectprofile ./internal/specarchive ./internal/feature ./pkg/cli -run Profile -count=1` and `go test ./internal/specarchive` | included in `CI / test` | yes | Covers profile resolution, worktree isolation, source-policy checks, and archive behavior. |
| Project check | `kit check --project` (includes the 300-line source audit and CI workflow hygiene checks) | `CI / project-check` | yes | Also verifies the managed contract block, rule documents, and `.github/workflows/` hygiene |

For an upstream compatibility smoke test, build the Mint CLI from the current
official release commit and pass its absolute path as `KIT_TEST_MINT`. Run
`go test ./pkg/cli -run TestMintPipelinePreparationActualMixedHistory -count=1`
to exercise the resolved release and changelog against a temporary Git history.
The default suite runs without a Mint executable.

The README application-card workflow fixture runs the embedded GitHub Script
steps against a local API stub. Run
`go test ./internal/applicationcard -run TestApplicationCardWorkflow -v` with
Node on PATH to verify proposal creation, retry behavior, and ownership checks.

## High-Level Suites

| Suite | Type | Environment | Command | Automation | Evidence |
| --- | --- | --- | --- | --- | --- |
| None | not applicable | not applicable | not applicable | not applicable | Kit is a local CLI; end-to-end behavior is covered by Go integration tests |

## Agent Guidance Changes

When a change can affect agent behavior, compare the current guidance and one proposed change at a time on the same representative tasks. Use fresh sessions in the same native agent host with the same model, reasoning settings, and tool access. Record the settings the host exposes.

Choose cases that check the intended change and the behavior it must preserve. For example, ask for a one-line status, give the agent a task with one blocked acceptance criterion, and challenge a finding with new evidence. Check the requested format, scope and approvals, and evidence for completion. Record the observed differences and any unrun checks in the relevant spec or PR. The Go checks verify the distributed files. The native-host comparison checks how agents use them.

## Environment Preflights

- Kit's Go commands are noninteractive and use the toolchain declared in `go.mod`; no personal interactive shell, service, or project activation is required for the hermetic suite
- Run from the intended repository/worktree root; use `command -v go` and `go version` to verify the selected toolchain
- If local tooling depends on personal shell initialization, use the current user's approved host configuration; do not copy it into this shared reference
- Go version comes from `go.mod`
- No services, databases, browsers, or cloud targets are required; production environments are not applicable

## Credentials And Test Data

- Tests need no credentials; registry and GitHub calls are stubbed
- Test binaries and development builds never record usage; set `KIT_USAGE_DISABLED=1` when running a released binary against scratch projects
- Follow `rules/deletion-safety.md` for cleanup: default retained state to recoverable deletion and require exact post-outline manual confirmation before hard delete

## Evidence And Retention

- Keep `tmp/` ignored; CI results live in the GitHub Actions run for the pull request
- `tests/RUN_STATUS.md` is not applicable because Kit has no high-level suites

## Automation And Fallbacks

- `.github/workflows/ci.yml` runs parallel `lint`, `test`, and `project-check` jobs on every pull request with `concurrency.cancel-in-progress: true` and `timeout-minutes: 10`
- Release workflows rerun `make vet` and `make test` before tagging

## CI Performance

- Target PR wall-clock latency: p50 under 60s, p95 under 120s on `ubuntu-latest`
- Parallelism and sharding: `lint`, `test`, and `project-check` run concurrently with no `needs:` edges; Go runs package tests in parallel natively
- Caching and snapshots: shallow checkout (`fetch-depth: 1`) on all PR jobs; Go module and build caches restored via `actions/setup-go@v6` (`cache: true`) and linter cache via `golangci/golangci-lint-action@v8`
- Runner sizing: standard GitHub-hosted `ubuntu-latest`; upgrade to larger or fast-boot runners only when measured execution time dominates startup latency
- Scope rules: 100% of Go unit and integration tests run on every PR; `docs/references/rules/*.md` is embedded into the binary via `rules.go` and must never be path-ignored from `test` or `project-check`

## Known Gaps

- None known
