# Kit Commands

Every command below does deterministic work that an agent cannot reproduce as
safely or cheaply by itself. Agents are the primary callers; commands avoid
interactive prompts unless a human runs them in a terminal.

One path per job: `kit init` creates a project, `kit reconcile` is the only
command that migrates or repairs an existing one (and from the primary checkout
it writes only to a linked worktree), and `kit health` diagnoses.

## Functionality Guide

Use `kit guide` as the official coding-agent command index. It lists installed
command paths and repository artifact types. Retrieve detailed guidance for an
exact command path with `kit guide reconcile` or `kit guide rules view`.
`kit guide --json` returns the full schema v1 catalog. Add the command path
to get a one-command JSON result.

The guide derives command descriptions, usage, examples, and visible flags
from Cobra. It works outside a project without network access, configuration
remediation, or usage recording. `kit <command> --help` also remains available.

## Build from source

Clone the repository and run `make build` to write `bin/kit`. Run
`make install-git-hooks` to enable the repository's Git hooks.

## Bootstrap And Memory

| Command | Why it exists |
| --- | --- |
| `kit init` | Creates a new Kit project: `.kit.yaml`, the universal contract in `AGENTS.md`/`CLAUDE.md`/Copilot instructions, the Constitution starter, `DESIGN.md`, `SECURITY.md`, `docs/references/testing.md`, `docs/sops/README.md`, the core rules shipped with this binary, and the developer-experience starter files. The GitHub issue template is opt-in (`--issue-template` or `issues.issue_template: true`). Prints a create/overwrite/skip plan, warns about existing files and issue templates, forms, and `config.yml`, and asks before overwriting. A non-interactive run skips those files unless `--force`. `--dry-run` prints the plan and writes nothing. Refuses to run where `.kit.yaml` exists or inside an existing Kit project; use `kit reconcile`. Copies its setup prompt to the clipboard only at a terminal and prints it otherwise. |
| `kit spec <feature>` | Allocates a worktree-safe feature number and scaffolds or adopts `docs/specs/<id>-<feature>/SPEC.md`. |

### Project-owned SOPs

Init and reconcile create `docs/sops/README.md` only when missing. Existing
content is preserved even with `--force` or an explicit file selection. Agents
create `docs/sops/<slug>/SOP.md` directly using [the guide](sops/README.md) and
[SOP rules](references/rules/standard-operating-procedures.md). There is no SOP
creation, execution, or project-directory discovery command in this change;
use repository search and file reads. Kit does not validate SOP executability.

For a local SOP, confirm that Git ignores your intended path before you write
it in the primary checkout. Use
`git check-ignore -- docs/sops/local/example/SOP.md` with your path. Init
adds the ignore entry. Reconcile from the primary checkout adds it in the
`kit-reconcile` worktree. Merge the change and update the primary checkout
to receive the entry. Keep a separate backup for local SOPs.

## README application card

`kit init` and `kit reconcile` install the upkeep rule, seed a missing card, and
install the [README application card workflow](../.github/workflows/readme-application-card.yml)
if absent. Kit leaves existing cards for their owners and reports missing or
malformed cards through `kit check --project`. The initial rows say Unknown
until the project can cite authoritative code, tests, or docs. To insert the
card in an existing README during noninteractive init, use `kit init --force`
under the normal init write-confirmation rules. Use
`kit reconcile --application-card --dry-run --diff` to preview a README-only
insertion. If Kit cannot find a safe insertion point in a custom opening, add
the card manually under the description.

The workflow can propose the same insertion in a pull request from the trusted
default branch. For each confirmed Kit-owned repository, set the repository
Actions variable `KIT_APPLICATION_CARD_REPOSITORY` to its exact `owner/repo`
and allow GitHub Actions to create pull requests if permitted by repository
policy. Allow the workflow to use a published Kit version that includes
`--application-card`. The weekly or manual run leaves the default branch
untouched and reuses the recorded proposal. Review the PR and fill any Unknown
cells from source evidence. GitHub may require someone with write access to
approve the workflow runs on an Actions-created PR. Merge and release follow
the project's own process.

## Rules

| Command | Why it exists |
| --- | --- |
| `kit rules add` | Installs a rule shipped with this Kit version (for example the optional `readme-header-tagline` or `llms-txt`), or creates a project rule. |
| `kit rules list` / `kit rules view <slug>` | List installed local rules, or view one local or shipped rule by slug. |

Rules ship inside the Kit binary. A released binary installs exactly the rules
it was built and tested with; nothing is fetched from GitHub. Unmodified
installed rules update on refresh; locally edited rules are preserved and
reported unless `--force` is used.

## Kit profiles

See [Kit without committed setup files](configuration.md#kit-without-committed-setup-files)
for the two storage modes and the archive workflow.

| Command | Why it exists |
| --- | --- |
| `kit init --uncommitted` / `kit init --external` | Enrolls this GitHub checkout in checkout-local or external storage. |
| `kit profile guidance` | Prints the artifact paths to give an agent working in the source checkout. |
| `kit archive snapshot <pr> [feature]` | Saves the working spec for the exact head of a ready GitHub PR. |
| `kit archive finalize <pr>` | Archives the matching snapshot after GitHub confirms the merge. |
| `kit archive read <pr\|merge-commit>` | Prints the archived Markdown by PR number or full merge commit. |

## Validation And Maintenance

| Command | Why it exists |
| --- | --- |
| `kit inspect [--path <directory>] [--json]` | Lists current local rulesets, SOPs, and key project guidance. Starts in the current directory by default and finds the nearest containing Kit project. `--path` selects a project or nested directory without changing cwd. JSON schema version 1 preserves ordered entries, metadata, states, and errors. Invalid entries stay visible and produce a nonzero exit status. Paths outside the project and symlink guidance are rejected. Never repairs configuration, executes instructions, writes files, uses the network, or records telemetry in repository mode. An enrolled checkout with a changed origin re-verifies project identity. |
| `kit check [feature]` / `kit check --project` | Validates spec front matter and relationships, duplicate feature numbers, rule documents, the managed contract block, and, when `.kit.yaml` sets `source_file_line_limit`, handwritten source-file length. Exits non-zero on blocking findings. |
| `kit reconcile` | Migrates a project created by any Kit release to the current structure, then audits project documents. Keeps project and edited content, removes only unmodified retired Kit files that Git can restore, and reports what it kept. Prints the same create/overwrite/skip plan as init. `--issue-template` opts in to the GitHub issue template. An exact shipped copy keeps updating without that flag. From the primary checkout in repository mode it writes to a `kit-reconcile` linked worktree. In a Kit profile it updates shared Kit storage. `--dry-run --diff` previews; `--force` also replaces edited Kit sections and edited shipped rules. Prints any remaining findings as severity, file, issue, and fix. Kit cannot list issue templates inherited from an organization `.github` repository. When `gh` can identify an organization owner, init and reconcile warn that a local template overrides those inherited templates. |
| `kit health` | Read-only diagnosis for people and scheduled automation: reports what `kit reconcile` would change (`--diff` shows it), runs the project check, and exits non-zero only when that check fails. Never writes. |
| `kit registry status` | Cheap read-only report of whether Kit-managed files and rules match this binary. |
| `kit status` | Current feature and Kit-managed state. |
| `kit config check` | Validates `.kit.yaml`, including optional `shell.command`, reports the shell source (`user` or `command`), and, interactively, repairs the AWS context. `--json` is read-only. Shell reporting does not execute the configured prefix or verify runtime readiness. |
| `kit aws verify` | Verifies the configured AWS profile, account, and Region before AWS work. |

### Inspect local guidance

Run `kit inspect` from a project or any nested directory. Use
`kit inspect --path ../another-project --json` to select another project.
The report covers installed guidance. Shipped but uninstalled rules and
historical specs are outside its scope.

Schema version 1 returns `project_root`, config findings, ordered `entries`,
and `errors`. Empty `findings` is `[]`. Each entry has a project-relative
path, kind, state, and explicit `active` boolean. Rule and SOP metadata
includes descriptions and status. SOPs also include an owner. Missing
configured files have state `missing`. Unknown status is never active.

See [Kit configuration](configuration.md) for `kit config set` and
`kit config worktree-env`.

## Local Usage

| Command | Why it exists |
| --- | --- |
| `kit usage report` / `status` / `refresh` / `clear` / `enable` / `disable` | Local, minimal command-usage evidence for deciding what Kit should keep. |

Kit records minimal local command events by default to help maintainers
identify unused commands. It never records command arguments, output,
repository names, paths, file content, environment values, or secrets.
Project identity is local and pseudonymous. Kit keeps data on the machine for
at most 365 days and limits storage to 16 MiB total, with 2 MiB shards.
Unversioned development builds, test binaries, and processes with
`KIT_USAGE_DISABLED=1` never record.

```bash
kit usage status
kit usage report --since 90d
kit usage refresh
kit usage disable --global
kit usage clear --all --yes
```

A global disable is absolute. Project-level enable or disable is stored in that
repository's `.kit.yaml`. Usage commands and help lookups do not record usage.

## Utilities

`kit upgrade`, `kit version`, `kit completion`, and `kit help`.

## Mint integration

For a Mint v1 deployment project with a team-first schema 2 `.mint.yaml` and
reviewed build, promotion and observation adapters:

```bash
kit init --mint                         # new Kit project
kit reconcile --mint --dry-run --diff    # existing Kit project: preview
kit reconcile --mint                    # create a missing controller
```

Kit runs the latest published v1 renderer with Go and uses that release's
immutable action commit in the generated controller. The renderer uses the
policy's environment names and adapter workflow names. Mint v2 leaves deployment
orchestration to project workflows, so `--mint` reports that the controller
scaffold is unavailable once v2 is the latest release. Existing controllers
remain project owned. Controller scaffolding never activates a deployment.

`kit init` adds a Mint release starter when no workflows exist. Each run
resolves the latest stable GitHub Release and loads its Mint Action. Existing
workflow structure and Mint integration are preserved. To add release
metadata, an enriched changelog and artifact retention to an existing job, select
its placement explicitly:

```bash
kit reconcile --mint-workflow .github/workflows/deploy.yaml \
  --mint-job deploy --mint-before-step publish --dry-run --diff
# Remove --dry-run --diff to apply after reviewing the preview.
```

If placement is missing, Kit reports what to select. Use
`kit reconcile --mint-workflows --dry-run --diff` to preview the scaffold plan
for an existing project. Kit adds files and preparation steps. Mint and the
project own release policy and the use of generated outputs. The added steps
require Bash, GitHub CLI, and a checkout at the workspace root.
On a runner without `gh`, install it or add a setup step before Mint.

During init and reconcile, Kit refreshes supported `jamesonstone/mint` Action
references to the latest verified published stable release. Stable version tags
remain tags; full commit SHA pins become the verified release commit SHA. Custom
refs, shared YAML anchors and aliases, and action commands or inputs
unsupported by the latest release are preserved with a diagnostic. Lookup
failures stop init and reconcile before writes. Preview with
`kit reconcile --dry-run --diff`.
Kit does not manage an installed Mint executable.

Mint supports explicit Linear links in generated changelogs. Private ticket
details are not fetched, and published release notes keep their subject-based format.

See the [Mint deployment lifecycle](references/rules/mint-deployment-lifecycle.md)
for prerequisites and operation.

## Design and security document lifecycle

`kit init` scaffolds canonical `DESIGN.md` (a minimal, clean initial design in
the [`google-labs-code/design.md`](https://github.com/google-labs-code/design.md)
format) and `SECURITY.md` without replacing existing policies. `kit reconcile`
adds missing documents, updates unchanged Kit defaults, and preserves edited
documents as project-owned. The existing
`.kit.yaml` artifact registry supplies installed-hash evidence. Use
`kit reconcile --dry-run --diff --file SECURITY.md` to preview, including any
ownership metadata change. Customized documents require explicit
`--force --file SECURITY.md` (or `DESIGN.md`) to accept Kit defaults; review the
diff first. Whole-project `--force` preserves them. Set the project-owned reporting
details in `SECURITY.md`, including the reporting channel, supported
versions, and response expectations.

Agent instructions reference design guidance for UI/UX/design and security
guidance for security-relevant engineering. The Constitution remains the source
of project invariants; contextual rules provide procedures. `kit check --project`
checks presence, readability, and nonempty content, and reports preserved
customizations as nonblocking advisories. It does not certify design quality,
security, reporting-channel availability, or runtime enforcement.

Existing security policies are discovered in `.github/SECURITY.md`, `SECURITY.md`,
then `docs/SECURITY.md` order. Init and reconcile preserve a non-root policy
without creating or registering a root placeholder. Agents read the first
existing policy in that order. Explicit `--force --file SECURITY.md` can create
or replace the root document; it never edits non-root policies.

## Removed In Version 3

These no longer exist: `kit context resolve` and the workflow manifests under
`docs/references/workflows/`, `kit capabilities`, `kit dispatch`, `kit pr fix`,
`kit pr orchestrate`, `kit improve run`, `kit instructions`, `kit rules link`,
the `--profile` and `--single-agent` flags, the reconcile agent prompt and its `--copy`, `--prompt-only`, `--migrate-references`, and `--migrate-verification` flags, and the generated
`docs/PROJECT_PROGRESS_SUMMARY.md`. The universal contract and each rule's
`Applies When` section replace workflow routing; hosts already expose their
own tools, delegation, and command help.
