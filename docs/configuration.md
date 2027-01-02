# Kit Configuration

## Configuration files

Kit reads and writes global configuration at `$XDG_CONFIG_HOME/kit/.kit.yaml`
when `XDG_CONFIG_HOME` is absolute and nonempty. Otherwise it uses
`~/.config/kit/.kit.yaml`. For unset global keys, Kit reads `~/.kit/.kit.yaml`
and then `~/.config/kit/.kit.yaml` if it differs from the canonical path.
Kit writes only to the canonical path and leaves fallback files in place. If
that path aliases a fallback, use a separate file for canonical writes.
Kit warns when it finds a fallback file. To clear the warning, merge any
settings you want to keep into the canonical file, preserving values already
set there. If the canonical config aliases the fallback, create a separate
canonical file first. Then move the fallback file aside. `kit config check --json`
includes the warning in its findings.

The repository `.kit.yaml` uses the same schema and overrides global defaults
key by key. A repository scalar, list, or explicit null replaces the global
value at that key. Issue routing, the issue-template opt-in, Agent Skills, and
repository schema and scaffold versions come from the repository. Reconcile writes only
repository-owned configuration. Generated README links use the repository's
configured GitHub identity or its origin. Keep user config private.

## Issue providers

GitHub Issues is the default, including noninteractive init. GitHub issue
branches use `GH-<issue number>`. Interactive init also offers Linear. Use
verified non-secret workspace and team identities for scripts:

```bash
kit init --issue-provider linear --linear-workspace acme \
  --linear-team-id '<verified-team-uuid>' --linear-team-key ENG
kit config set --issue-provider linear --linear-workspace acme \
  --linear-team-id '<verified-team-uuid>' --linear-team-key ENG --dry-run --json
```

Remove `--dry-run` to apply configuration, then run the returned reconciliation
commands. Add `--linear-project-id '<verified-project-uuid>'` for a project or
`--linear-project-id ''` to clear it. Switch back with
`kit config set --issue-provider github`. Configuration is repository-local:

```yaml
issues:
  provider: linear
  linear:
    workspace: acme
    team_id: <verified-team-uuid>
    team_key: ENG
    # project_id: <verified-project-uuid>
```

The setter preserves unrelated configuration. Credentials belong in the agent
host's authorized capability, never `.kit.yaml`. Ticket creation and lifecycle
updates follow Kit's agent instructions through that capability. Missing Linear
access stops ticket operations; it never falls back to GitHub.

During setup, the agent reads the verified Linear team's key through its
authorized connection. For a project with multiple teams, the selected issue
team supplies the key. `--linear-team-key` is optional for existing setups.
`kit init` and `kit config set` report the configured branch prefix. Use the exact Linear
issue identifier, such as `ENG-123`, as the branch and conventional commit
scope, with a full URL footer:

```text
feat(ENG-123): :sparkles: add invitations

Refs: https://linear.app/acme/issue/ENG-123
```

Keep the footer when squashing. Existing GitHub references remain supported.
Mint reads explicit links offline; bare Linear identifiers cannot resolve a URL.
Review committed text and link visibility before publication.

## Kit without committed setup files

Use a Kit profile when you want the harness in a GitHub checkout and need to
keep Kit files out of its commits. Run one of the following from the source
checkout:

```sh
kit init --uncommitted
kit init --external
```

`--uncommitted` puts shared guidance under the primary checkout’s excluded
`.kit-local/project/` and working specs under each worktree’s excluded
`.kit-local/`. `--external` keeps shared guidance and separate working lanes
in the per-project Kit data directory beside the global configuration. Kit resolves the project by verified GitHub repository
ID and keeps working specs separate by branch and worktree. Linked worktrees
of the enrolled clone can find the same project and archive. Enroll an
independent clone explicitly. Changing a registered clone’s storage mode requires
a separate migration of its local state. Ordinary `kit init` creates the existing
repository-backed setup.

Run `kit profile guidance` from the source worktree and give its output to
your agent at the start of the session. This provisions the worktree’s Kit
artifacts and prints the canonical entry file and paths to the contextual
rules, issue policy, application card, and working specs. Use the same source
checkout to run `kit spec`, `kit inspect`, `kit check --project`, and
`kit reconcile`. Source policy and required checks still apply. The shared application
card lives in Kit storage and keeps the same required fields. Enrollment
reports tracked application-card automation in the index and in the local
`origin/HEAD` ref, when available. Review any such automation before opting in.

Take a snapshot for the current ready PR head. Refresh the snapshot when the
working spec or PR head changes. After GitHub confirms the merge, finalize the
archive before cleaning up the worktree:

```sh
kit archive snapshot 42 improve-export
kit archive finalize 42
kit archive read 42
kit archive read <full-merge-commit>
```

A fresh linked worktree on the same machine resolves both archive lookups.
The profile and its specs are local to this machine. Check that the archive is
readable before removing a worktree that holds the only working copy. A hosted runner needs its
own approved source of those inputs. Keep existing hosted checks and use the
repository’s normal GitHub protections.

## Agent Skills

Enable this feature in a new project with `kit init --agent-skills`. To add
discovery roots at init, repeat `--agent-skill-link-root` once per directory:

```sh
kit init --agent-skills --agent-skill-link-root .claude/skills
```

In an existing Kit project, add these settings to the repository's `.kit.yaml`:

```yaml
agent_skills:
  enabled: true
  link_roots:
    - .claude/skills
```

Use `kit reconcile --dry-run --diff` to review the guide and proposed links.
Run `kit reconcile` in your delivery worktree with the config and bundles in
place. From the primary checkout, a writing run uses Kit's linked reconcile
worktree and reads the files in that checkout. Commit the guide and any
discovery links you want teammates to receive.

With `agent_skills.enabled: true` and no link roots, Kit creates only the
project-owned authoring guide if it is missing. Codex already discovers
repository skills in `.agents/skills`. Claude Code uses `.claude/skills` for
project discovery and supports linked skill directories. The example is an
explicit root. Each host controls discovery, invocation, and permissions.
[Codex skill locations](https://learn.chatgpt.com/docs/build-skills#where-codex-loads-local-skills),
[Claude Code skill locations](https://code.claude.com/docs/en/skills#choose-where-skills-load)

Write the canonical bundle at `.agents/skills/<name>/SKILL.md`. Use YAML
front matter with `name` and a short `description` that tells an agent when
to use the skill. Follow the front matter with concise Markdown instructions.
Keep supporting files in the same bundle and refer to them with paths relative
to the skill root, such as `references/checklist.md`. A whole-directory
relative link keeps those paths usable. [Agent Skills specification](https://agentskills.io/specification),
[upstream repository](https://github.com/agentskills/agentskills)

When enabled, `kit check --project` validates canonical bundles. Kit requires
the exact `SKILL.md` filename and literal directory/name match. Limits count
Unicode code points. Names can use lowercase or uncased Unicode letters,
Unicode numbers, and single internal hyphens. Kit rejects duplicate and merge
keys, checks the types of standard fields, and reports host extensions as
advisories. The experimental `allowed-tools` field is metadata. Kit does
not resolve references or run skill content.
[Upstream reference validator](https://github.com/agentskills/agentskills/blob/main/skills-ref/src/skills_ref/validator.py)

Discovery roots must be separate repository-relative directories with real
parents, outside Git metadata and the canonical skills tree. Kit reports
unsafe roots and preserves existing files, directories, and links at occupied
destinations, including broken links. A relative link that resolves to the canonical bundle is
already current. Reconcile adds links for valid bundles at other available
destinations. It preserves the authoring guide, including with `--force`. If a path becomes
occupied during apply, Kit keeps completed writes. Resolve the reported
conflict and run reconcile again.

If you disable the feature, change roots, or remove a bundle, review any old
links and remove them yourself if they are no longer needed.

## Shell and project environments

Kit ships a `shell-environment` rule for commands that depend on shell startup,
PATH, version managers, or project activation. Each project records its command
environment in `docs/references/testing.md` under Environment Preflights, or links
existing environment documentation there. Keep the working directory, toolchain,
activation, safe probes, and local/CI differences project-owned. Each team member
keeps personal host settings in their own global agent instructions.

An omitted `shell` setting uses each user's initialized interactive-login shell
on the execution host. A project can specify an exact invocation in `.kit.yaml`:

```yaml
shell:
  command: [zsh, -lic]
```

This is an executable/options prefix, not shell source. The agent appends its
task command as one argument. `shell: {}` or `command: []` restores the user
environment default. No variable or tilde expansion occurs in the prefix;
keep personal paths and secrets out of shared configuration. Use the shell's
own options, including its command-execution flag, for other shells or wrappers.
Run `kit config check --json` to validate configuration and see `shell: user`
or `shell: command`. These describe the configuration source, not a live shell.
Kit does not launch the shell itself or change its own subprocess environment.
Functions must run inside the initialized shell; only exported variables reach
child processes. Explicit script and CI execution contracts remain authoritative.

New projects receive the rule through `kit init`. Existing projects receive it
through `kit reconcile` after upgrading to a release that includes it; preview
with `kit reconcile --dry-run --diff`. Edited references and customized rules
stay preserved. Shell guidance does not change startup files, execution-host
settings, or network permissions, and cannot guarantee host compliance.

## Trust a worktree direnv loader

Put the local policy in `$XDG_CONFIG_HOME/kit/direnv-trust.json` (default
`~/.config/kit/direnv-trust.json`). Use the physical absolute path of each
primary checkout as its JSON key. The policy must be an operator-owned regular
file, not a symlink, in a protected configuration path. On Windows, use native
manual approval.

Choose one trust mode per clone:

- **Source approval:** Set the value to `"source-approved"`. Review the
  primary checkout's regular `.envrc` and run `direnv allow <primary-checkout>`
  once per revision. Kit requires that explicit native approval for the exact
  current bytes; a direnv allowlist does not count. The worktree's `.envrc` must
  be a direct link to the primary checkout's literal `.envrc`. Kit does not
  change the file or grant inherited approval to a separate worktree loader.
  Use the manual fallback below for a separate loader.
- **Checksum pin:** Set the value to the reviewed loader's 64-digit SHA-256
  digest. Kit accepts a matching regular worktree loader or a link to the
  primary loader. Review any change before updating the pin.

`kit config worktree-env <primary-checkout> <worktree>` grants native approval
to a matching loader in a registered worktree on a branch. It accepts multiple
checkout pairs and validates them before applying approvals. In either mode,
review code sourced by the loader separately; the approval covers only its
own bytes. New automatic approvals use the native record format of direnv
2.37.1 only.

For an unsupported version, a legacy store, or a separate loader that you
manage manually, remove that clone's `"source-approved"` entry, then review
and approve the selected loader with native direnv. Leave other entries and
checksum pins unchanged.

Kit does not change direnv configuration or clear a denial. In source mode a
deny at the primary checkout or worktree blocks preparation. Removing a policy
entry or later denying the primary loader does not revoke existing native
worktree approvals. To revoke one, run `direnv deny <worktree>`.

## Work Ledger configuration

Kit accepts existing `work_ledger` configuration for compatibility. Kit no
longer generates agent instructions or syncs items for that setting.

[Plane](https://plane.so) is the supported provider for legacy configuration.
The reserved providers `linear`, `jira`, and `notion` fail validation.

```yaml
work_ledger:
  provider: plane
  owner_label: <owner-label>
  plane:
    workspace: <workspace>
    project: <project>
```

Omitted state names mean `Active`, `In review`, and `Done`. Set
`work_ledger.provider: none` in a repository to turn off a global ledger there.
`kit config check --json` identifies obsolete flat ledger keys. Update them
to the schema above before running reconcile.
