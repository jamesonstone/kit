---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "deliver"
feature:
  id: "0112"
  slug: "architecture-diagrams"
  dir: "0112-architecture-diagrams"
---
# SPEC

## PURPOSE

Give coding agents one repeatable visual modeling system for software
architecture and data-flow diagrams. Agents first write a compact declarative
graph, then render a static inline SVG with directional flow animation. The
result stays diffable, readable, and ready for a later spec-to-SVG renderer.

## CONTEXT

- Issue #329, branch `GH-329`, worktree `~/worktrees/jamesonstone/kit/GH-329`.
- Shared rules ship in the Kit binary from `docs/references/rules/*.md`.
  `registry_scope: downstream` installs a rule by default. Optional rules
  install only through `kit rules add`.
- The universal contract routes contextual work. `backend-service-architecture`
  and `frontend-application-architecture` already cover code structure. No
  shipped rule covered diagram modeling, SVG grammar, or flow animation.
- `docs/references/README.md` is the human index. `rules.go` embeds top-level
  rule Markdown. Init and reconcile install downstream rules without a Go
  registry enumeration.
- Baseline `kit status` reported an unrelated `auto-assign.yml` refresh. This
  lane did not absorb that change. Targeted `--file` reconcile updated the
  contract entry files and `.kit.yaml`.

## REQUIREMENTS

- Ship one downstream contextual rule with purpose, applies-when, declarative
  graph schema, visual tokens, animation mechanics, a golden SVG example,
  anti-patterns, and a verification checklist.
- Route the rule from the universal contract when an agent creates or updates
  architecture, system, or data-flow diagrams.
- Keep the golden example self-contained, valid SVG with `viewBox`, static
  nodes, directional animation, and `prefers-reduced-motion` handling.
- Add distribution and golden-example tests. Keep handwritten Go files at or
  under 300 lines.
- Out of scope: a standalone CLI or renderer package.

## ACCEPTED PLAN

1. Add `docs/references/rules/architecture-diagrams.md` as a downstream rule.
2. Add one contract trigger and regenerate the three agent entry files.
3. Add the references index row and register the rule in Kit's `.kit.yaml`.
4. Add Go tests for default installation, contract routing, and the golden SVG.
5. Run repository validation, fresh-context review, and open a ready PR.

## DECISIONS

- Downstream default, not optional: the issue asks for one grammar across
  Kit-managed repositories. Optional install would leave most agents without it.
- Conditional read policy: agents load the rule only for diagram work.
- Declarative YAML graph before SVG: keeps diagrams diffable and renderer-ready
  without adding a CLI in this change.
- CSS `stroke-dashoffset` and `offset-path` in the golden example: both pause
  under `prefers-reduced-motion`. SMIL `animateMotion` remains allowed when
  packets hide under reduced motion.
- Color tokens follow Kit `DESIGN.md` neutrals plus four semantic flow colors
  with WCAG-minded contrast on white.
- Targeted reconcile only: do not refresh unrelated `auto-assign.yml` or write
  `.env` / `.envrc` into this lane.
- Golden-example delays equal `(phase - 1) * 0.35s` so response follows the
  partner call.
- Diagram-scoped prefixes (`oi` for `order-intake`) keep class, marker, and
  path IDs unique on a multi-diagram page.
- Presentation attributes keep the golden SVG readable if GitHub Markdown
  strips `<style>`.

## DISCOVERIES

- The first golden layout sent connectors through the Fulfillment and queue
  nodes. The shipped example routes those edges around the nodes.
- Headless Chrome rendered the golden SVG. Reduced-motion behavior was checked
  from the CSS source, not from a live media-query toggle in the browser.
- A later Chrome pass with `--force-prefers-reduced-motion` hid packets and
  left solid arrows. A style-stripped render stayed readable from presentation
  attributes.

## VALIDATION

Observed on the GH-329 worktree after the prefix and fallback refinement:

- PASS: `gofmt -l .` printed nothing.
- PASS: `make vet`.
- PASS: `make lint` (`golangci-lint` 2.11.0) reported 0 issues.
- PASS: `go test ./... -count=1`, including `TestArchitectureDiagramsInstallsByDefaultAcrossGenerations`, `TestArchitectureDiagramsRuleAndGoldenSVG`, `TestShippedRulesKeepTheirInvariants`, and `TestUniversalContract*`.
- PASS: `make build`.
- PASS: targeted `kit reconcile --file .kit.yaml --file docs/references/rules/architecture-diagrams.md` updated only the installed hash.
- PASS: `KIT_USAGE_DISABLED=1 ./bin/kit check --project` with the existing non-blocking `docs/references/README.md` advisory.
- PASS: `KIT_USAGE_DISABLED=1 ./bin/kit check 0112-architecture-diagrams`.
- PASS: `git diff --check`.
- PASS: headless Chrome screenshots of the scoped golden SVG, the style-stripped fallback, and `--force-prefers-reduced-motion`.
- Fresh-context review: PASS on the uncommitted refinement snapshot covering the scoped prefix, stagger formula, routing hints, bidirectional guidance, typography, GitHub fallback, golden SVG, tests, and hash.
- Hosted PR CI: not run yet on the refinement head.
- Not checked: downstream `kit reconcile` in a consumer repository.

## OUTCOME

Shipped the downstream `architecture-diagrams` rule, contract routing, index
row, registry entry, and tests. No renderer package was added. Merge, release,
and downstream rollout remain outside this lane.

## REPOSITORY MEMORY

- Created `docs/specs/0112-architecture-diagrams/SPEC.md` for rationale.
- Added `docs/references/rules/architecture-diagrams.md` and routed it from
  `internal/templates/universal_contract.md`.
- Updated agent entry files, `docs/references/README.md`, and `.kit.yaml`.
- Left `docs/CONSTITUTION.md` unchanged: rule distribution is already an
  invariant, and this change does not add a command.
