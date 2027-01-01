# Project Agent Skills

Put each skill in its own directory here. Give the directory and the `name`
field in its `SKILL.md` the same name. Add YAML front matter with a short
`description` that tells the agent when to use the skill. Follow it with
concise Markdown instructions. Put supporting files in the bundle and link to
them relative to its root, for example `references/checklist.md`.

Run `kit check --project` to validate the canonical bundles. If an agent host
uses a different discovery directory, list it under `agent_skills.link_roots`
in `.kit.yaml` and run `kit reconcile`. Edit the canonical bundle. The agent
host controls discovery and execution.

If a Kit change affects a command or workflow documented in a skill, update
that skill in the same pull request. Point the skill to `kit guide` or the
relevant canonical repository guidance.

[Agent Skills specification](https://agentskills.io/specification)
