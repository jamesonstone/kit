---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "complete"
feature:
  id: "0114"
  slug: "agent-skills"
  dir: "0114-agent-skills"
---
# SPEC

## PURPOSE

Let teams maintain a portable Agent Skills bundle in the repository and expose it at additional discovery paths when their agent host needs them.

## CONTEXT

[GH-337](https://github.com/jamesonstone/kit/issues/337) tracks the approved implementation. Specs 0006, 0009, and 0032 describe earlier skills work. The mining command and project `skills_dir` setting are retired. Feature-spec skill references retain their existing behavior.

The [Agent Skills specification](https://agentskills.io/specification) defines the bundle format. [Codex](https://learn.chatgpt.com/docs/build-skills#where-codex-loads-local-skills) discovers repository skills directly under `.agents/skills`. [Claude Code](https://code.claude.com/docs/en/skills#choose-where-skills-load) documents project discovery under `.claude/skills` and support for symlinked skill directories.

## REQUIREMENTS

- Enable only through repository configuration or explicit init flags. No default discovery roots.
- Create a project-owned authoring guide once. Validate canonical bundles in the opted-in project check. Treat unknown top-level host fields as advisories.
- Link valid directories with relative symlinks. Keep dry runs read-only, preserve occupied paths even with force, and leave existing links in place after configuration or bundle changes.
- Preserve the native host's responsibility for discovery, interpretation, and execution. Keep the existing command surface, project-memory model, and universal contract.

## ACCEPTED PLAN

Add repository-only configuration, a shared init/reconcile planner, and read-only project findings. Reuse file planning, preview, and apply reporting. Apply skill additions with containment and exclusive creation checks. Verify the default, opt-in, portability, preservation, path safety, and retry behavior with Go fixtures. Document setup and deliver the companion research post for review.

## DECISIONS

- Keep one authored source under `.agents/skills/<name>/`. Projects choose additional discovery roots explicitly. Use relative links to expose the entire bundle.
- Count Unicode code points. Permit Unicode letters with no uppercase form in the input and Unicode numbers, consistent with the intent of the upstream reference validator. Match the directory name literally and require the name as written to meet the format rules.
- Reconciliation is additive. Creation conflicts preserve the local entries and report their paths.
- Update affected skills in the same pull request when a Kit command or workflow they describe changes. Skills point to the canonical guidance. The Constitution and the scaffolded authoring guide record this maintenance rule.

## DISCOVERIES

- Go's Windows directory-link inference needs the repository as its root. Kit pins real destination ancestors during creation and uses a project-rooted link operation on Windows.
- Complete the normal scaffold transaction first. Skill additions then use exclusive creation. On failure, preserve completed writes so rollback cannot unlink a destination another process replaced.
- The primary checkout still routes writes through the linked reconcile lane, including additions at explicitly configured roots ignored by Git.

## VALIDATION

- Mac validation covers repository opt-in, strict format and warning behavior, dry runs, init and reconcile parity, relative links in two roots, resource reads, ignored-root worktree routing, and existing entry preservation. It also checks stale plans, unsafe inputs, and partial apply retries.
- The compiled CLI smoke test covered init preview, init, reading a bundled reference through a real relative link, project check, and reconcile preview. Formatting, vet, lint, build, project check, and targeted race tests passed. The project check reported the existing nonblocking retired-file advisory.
- A Windows amd64 build passed at the declared Go 1.25.12 baseline. Windows filesystem behavior and live model-driven reference following were not exercised here. The prior isolated Claude Code 2.1.358 probe established startup discovery and pre-model access through a link in that setup.

## OUTCOME

Kit init and whole-project reconcile create the guide and add links only for opted-in projects. The project check validates canonical bundles. Discovery paths remain explicit, and normal init and migration behavior retain their existing ownership boundaries. The Kit and companion website changes are delivered for review.

## REPOSITORY MEMORY

This spec records the feature decisions. Update the README application card and project validation reference with the implemented behavior.
