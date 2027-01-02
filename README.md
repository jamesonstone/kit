```text
██╗  ██╗██╗████████╗
██║ ██╔╝██║╚══██╔══╝
█████╔╝ ██║   ██║
██╔═██╗ ██║   ██║
██║  ██╗██║   ██║
╚═╝  ╚═╝╚═╝   ╚═╝

              repository-local contract for coding agents
```

Kit is a command-line tool that gives coding agents a provider-neutral,
repository-local contract, contextual rules, and a place to record project
decisions. Use Kit to set up, validate, and update project guidance.

| Application card | Repository evidence |
| --- | --- |
| Purpose & scope | Repository-local guidance, project memory, and maintenance tools for coding agents. [Constitution](docs/CONSTITUTION.md) |
| Entry points & code map | The [Go CLI](cmd/kit/main.go) uses [command handlers](pkg/cli), [templates](internal/templates), and [embedded rules](rules.go). |
| Critical flows & dependencies | [Init](pkg/cli/init_plan.go) installs the scaffold. [Reconcile](pkg/cli/reconcile.go) plans updates, verifies Mint releases, and uses a [linked worktree](pkg/cli/reconcile_worktree.go) from the primary checkout. Opt-in [local Kit profiles](docs/configuration.md#kit-without-committed-setup-files) keep harness files outside commits. Opt-in [Agent Skills](docs/configuration.md#agent-skills) share one bundle across discovery paths. The [application-card workflow](.github/workflows/readme-application-card.yml) is opt-in. |
| Contracts & invariants | One [contract](internal/templates/universal_contract.md) renders into each agent entry file. Reconcile preserves [project-owned guidance](docs/CONSTITUTION.md#rules-initialization-reconciliation-and-health) and removes only restorable Kit output. [Worktree direnv trust](docs/configuration.md#trust-a-worktree-direnv-loader) is clone-local and opt-in. |
| Validation | Run `go test ./...` and `bin/kit check --project`, which validates opted-in skill bundles. See [CI](.github/workflows/ci.yml), the [testing reference](docs/references/testing.md), and [release evidence](docs/CONSTITUTION.md#delivery-and-release). |

[Visit the Kit website](https://jamesonstone.io/kit/).

<!-- BEGIN KIT-MANAGED README BADGES -->
[![Last commit](https://img.shields.io/github/last-commit/jamesonstone/kit)](https://github.com/jamesonstone/kit/commits) [![Open issues](https://img.shields.io/github/issues/jamesonstone/kit)](https://github.com/jamesonstone/kit/issues) [![Pull requests](https://img.shields.io/github/issues-pr/jamesonstone/kit)](https://github.com/jamesonstone/kit/pulls) [![CI](https://github.com/jamesonstone/kit/actions/workflows/ci.yml/badge.svg)](https://github.com/jamesonstone/kit/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/jamesonstone/kit)](https://github.com/jamesonstone/kit/releases)
<!-- END KIT-MANAGED README BADGES -->

## Install

```bash
go install github.com/jamesonstone/kit/v3/cmd/kit@latest
```

## Quick start

Run these commands from the project root.

| Task | Command |
| --- | --- |
| Set up a new project | `kit init --dry-run` to preview, then `kit init` |
| Update an existing Kit project | `kit reconcile --dry-run --diff` to preview, then `kit reconcile` |
| Start a feature spec | `kit spec my-feature` |
| Validate project guidance | `kit check --project` |
| Diagnose drift without writing | `kit health` |

Run `kit guide` to find commands. Use `kit guide <command>` for examples and flags.

## Documentation

- [Overview and project files](docs/overview.md)
- [Commands, application cards, and Mint integration](docs/commands.md)
- [Configuration, issue providers, and worktree environments](docs/configuration.md)
- [Project rules and procedures](docs/README.md#project-contract)
- [Migrate to v3](docs/migration-v3.md)

## License

MIT

## Maintainers

Maintained with 🪖 and ❤️ by [Jameson](https://github.com/jamesonstone) (`jamesonstone`).
