---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "deliver"
feature:
  id: "0107"
  slug: "design-md-format"
  dir: "0107-design-md-format"
---
# SPEC

## PURPOSE

Upgrade Kit's managed `DESIGN.md` template and self-hosted `DESIGN.md` to follow the format and best practices of `google-labs-code/design.md`, providing every initialized and reconciled project with a minimal, clean initial design system out of the box.

## CONTEXT

Issue: https://github.com/jamesonstone/kit/issues/311.

Spec `0095-design-security-guidance` added `DESIGN.md` and `SECURITY.md` to Kit's `project-guidance` managed artifacts across `kit init`, `kit reconcile`, `kit check --project`, `kit inspect`, `kit status`, and `kit guide`. However, the initial `internal/templates/design.md` was generic prose principles without structured YAML design tokens, canonical section ordering, or an initial visual design system.

`https://github.com/google-labs-code/design.md` defines an open, agent-oriented format combining machine-readable YAML design tokens (`version`, `name`, `description`, `colors`, `typography`, `spacing`, `rounded`, `components`) with concise human-readable prose across ten canonical `##` sections (`Overview` through `Do's and Don'ts`), validated by `@google/design.md lint` and exportable to Tailwind CSS and W3C DTCG tokens.

## REQUIREMENTS

- Replace `internal/templates/design.md` and Kit's self-hosted root `DESIGN.md` with a minimal, clean initial design system following `google-labs-code/design.md` best practices.
- Use YAML metadata front matter paired with interleaved fenced `yaml` token blocks inside canonical sections in exact spec order so tokens stay next to their prose rationale.
- Pass `@google/design.md lint` with zero errors and zero warnings (valid token references, `colors.primary`, WCAG AA >= 4.5:1 contrast on component pairs, zero orphaned color tokens, valid schema keys, canonical section order) and export cleanly to Tailwind and DTCG.
- Ensure `kit init` creates the canonical `DESIGN.md` with managed registry ownership in `.kit.yaml` while preserving any pre-existing custom `DESIGN.md`.
- Ensure `kit reconcile` creates missing `DESIGN.md`, upgrades unmodified prior Kit defaults (both via `.kit.yaml` `installed_hash` and by recognizing the exact prior shipped Kit `DESIGN.md` content), preserves local project edits with an advisory, and replaces customized files only with explicit `--force --file DESIGN.md`.
- Keep Kit's Go binary self-contained: do not add a Node/npm runtime dependency or invoke `@google/design.md` at runtime from `kit`.
- Update Kit's self-hosted `.kit.yaml` registry hash, unit/lifecycle tests, and concise documentation.

## ACCEPTED PLAN

1. Update `internal/templates/design.md` to a minimal, clean initial design ("Minimal Clean") following `google-labs-code/design.md` best practices, and validate it with `@google/design.md lint` and `export`.
2. Add exact prior-shipped default recognition (`IsShippedProjectGuidance`) in `internal/templates/project_guidance.go` and wire it into `pkg/cli/project_guidance.go` alongside `kitWroteUnmodified` so existing projects with an unmodified previous Kit `DESIGN.md` converge cleanly on `kit reconcile` even if registry metadata is absent, while any local edit remains preserved.
3. Update Kit's self-hosted `DESIGN.md` and `.kit.yaml` `installed_hash` by running the newly built `kit reconcile --file DESIGN.md`.
4. Update `internal/templates/project_guidance_test.go` to validate the `google-labs-code/design.md` template structure and add `pkg/cli/design_guidance_test.go` plus init preservation coverage in `pkg/cli/project_guidance_test.go`.
5. Update concise references in `README.md` and `docs/commands.md` noting the `google-labs-code/design.md` format for `DESIGN.md`.
6. Run full local validation, perform a cold fresh-context review, and deliver through a PR from `GH-311` alongside the companion harness research post.

## DECISIONS

- **Interleaved YAML blocks with metadata front matter over a single large front matter block:** Placing `version`, `name`, and `description` in YAML front matter and each token category (`colors`, `typography`, `spacing`, `rounded`, `components`) in a fenced `yaml` block inside its owning `##` section keeps tokens beside their prose rationale, matches `google-labs-code/design.md`'s `PHILOSOPHY.md` and `docs/spec.md`, and makes project customization easier without sacrificing tool compatibility.
- **Concrete minimal aesthetic over generic adjectives:** Following `PHILOSOPHY.md`, `Overview` anchors the default in a specific minimal visual referent (Swiss editorial typography on quiet paper with charcoal ink, hairline rules, and one cobalt accent) instead of vague adjectives.
- **Keep motion timing in prose rather than a top-level `motion:` YAML block:** The published `@google/design.md` CLI currently recognizes `colors`, `typography`, `spacing`, `rounded`, and `components` as export schema keys and emits a `token-like-ignored` warning for top-level `motion:`. Keeping motion rules in crisp prose under `## Motion & Micro-interaction` preserves canonical ordering and timing specificity while achieving 0 errors and 0 warnings under the published linter.
- **No runtime dependency on `@google/design.md`:** Kit remains a deterministic, offline Go binary with no Node/npm requirement; `internal/templates/project_guidance_test.go` checks canonical template structure in Go, while `@google/design.md lint` validates the shipped template during development.
- **Recognize exact prior shipped `DESIGN.md` hash in `IsShippedProjectGuidance`:** Mirrors `IsShippedPullRequestTemplate` and `legacy.RuleKnown` so projects carrying the exact earlier Kit default upgrade cleanly during `kit reconcile` without risking any customized project file.

## DISCOVERIES

- Running `@google/design.md lint` against the initial draft caught that published `@google/design.md` flags a top-level `motion:` YAML block with `token-like-ignored` even though `docs/spec.md` on upstream `main` documents it. Moving motion timing values to prose under `## Motion & Micro-interaction` cleared the warning immediately.
- Running the full Go test suite exposed a latent 64 KiB OS pipe deadlock in `pkg/cli/test_helpers_test.go`'s `captureStdout`: the larger canonical `DESIGN.md` pushed `TestMintPipelineReconcileDryRunAndForceIdempotence`'s unified diff over 65,536 bytes (`67,041` bytes), blocking `os.Stdout.Write` because `reader` was only drained after `function()` returned. Draining `reader` concurrently in a goroutine fixed the deadlock permanently.

## VALIDATION

- `npx -y @google/design.md lint DESIGN.md` and `npx -y @google/design.md lint internal/templates/design.md`: 0 errors, 0 warnings, 1 info (`11 colors, 7 typography scales, 4 rounding levels, 7 spacing tokens, 8 components`).
- `npx -y @google/design.md export --format css-tailwind|json-tailwind|dtcg internal/templates/design.md`: valid Tailwind v4 CSS `@theme`, Tailwind v3 JSON, and W3C DTCG JSON.
- `gofmt -l .` (empty), `git diff --check` (clean), `make vet` (pass), `make lint` (0 issues), `go test -race ./...` (all packages pass), `make build` (pass).
- `KIT_USAGE_DISABLED=1 bin/kit check --project`: pass (retains only pre-existing non-blocking advisory for `docs/references/README.md`; 324 eligible source/test files checked, 0 above 300 lines).
- Self-hosted `KIT_USAGE_DISABLED=1 bin/kit reconcile --file DESIGN.md` upgraded Kit's root `DESIGN.md` and `.kit.yaml` hash cleanly.
- Disposable scratch-directory CLI smoke test verified `bin/kit init --output-only` creates canonical `DESIGN.md` + managed `.kit.yaml` hash + passes `@google/design.md lint`, `bin/kit reconcile --file DESIGN.md` recreates missing `DESIGN.md`, preserves local edits with advisory, and converges on explicit `--force --file DESIGN.md`.

## OUTCOME

Replaced Kit's canonical `DESIGN.md` template and self-hosted `DESIGN.md` with a minimal, clean initial design system conforming to `google-labs-code/design.md`, added exact prior-shipped default recognition (`IsShippedProjectGuidance`) so unmodified earlier Kit defaults upgrade smoothly during `kit reconcile`, fixed the latent 64 KiB stdout-pipe deadlock in `captureStdout`, updated tests and documentation, and delivered from linked worktree `GH-311`.

## REPOSITORY MEMORY

- Created living spec `docs/specs/0107-design-md-format/SPEC.md` to record format decisions, linter compatibility findings, and ownership-upgrade rationale.
- Updated `DESIGN.md`, `.kit.yaml`, `README.md`, and `docs/commands.md`.
- Left `docs/CONSTITUTION.md` unchanged because its existing inventory already states that `kit init` scaffolds `DESIGN.md` and `kit reconcile` manages it.
