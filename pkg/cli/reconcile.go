package cli

import (
	"fmt"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/feature"
	"github.com/spf13/cobra"
)

var reconcileMint bool
var reconcileOutputOnly bool
var reconcileAll bool
var reconcileIncludeFiles bool
var reconcileForce bool
var reconcileDryRun bool
var reconcileDiff bool
var reconcileIssueTemplate bool
var reconcileRefreshFiles []string
var reconcileApplicationCard bool

var reconcileCmd = &cobra.Command{
	Use:   "reconcile [feature]",
	Short: "Migrate a Kit project to the current structure and audit its docs",
	Long: `Bring an existing Kit project, created by any Kit release, to the current
Kit structure, then audit project documents against the current contract.

Reconcile:
  - puts exactly one current Kit-managed contract block in AGENTS.md,
    CLAUDE.md, and .github/copilot-instructions.md, keeping project guidance
    outside the block
  - updates unedited Kit sections of docs/CONSTITUTION.md and its baseline
  - adds missing DESIGN.md and SECURITY.md, updates unchanged Kit defaults,
    and preserves project policies unless --force --file explicitly selects them
  - adds a missing README application card and its managed PR workflow
  - updates shipped rules Kit installed and nobody edited
  - removes retired Kit files (docs/agents/, docs/references/workflows/,
    docs/PROJECT_PROGRESS_SUMMARY.md, retired rules) only when they are exactly
    as a Kit release generated them and committed to Git, so Git can restore them
  - prunes retired rules and obsolete keys from .kit.yaml and records the
    current instruction_scaffold_version

Anything edited, ambiguous, or uncommitted is kept and reported. --force also
replaces edited Kit sections of pre-contract entry files and edited shipped
rules; sections Kit never wrote are always kept.

In the primary checkout, reconcile applies changes in a linked worktree on
branch kit-reconcile (created or reused) and prints where to review them.
Before writing, reconcile lists every file it would create, overwrite, or skip
and warns about existing issue templates, forms, and config.yml. Kit-owned
updates still apply. Creating the opt-in issue template beside an existing
issue setup asks first, or skips that file when the run is not interactive,
unless --force is set.

--issue-template opts in, records issues.issue_template: true, and creates the
template when it is missing. A file that exactly matches a shipped Kit issue
template keeps updating without that flag. Kit cannot list templates inherited
from an organization .github repository. When gh can identify an organization
owner, reconcile warns that a local template overrides them.

A whole-project reconcile creates the Agent Skills guide and requested discovery
links when agent_skills.enabled is true in .kit.yaml. It preserves occupied
destinations and leaves existing links in place when settings change.

Use --dry-run --diff to preview without writing anything.

Compatible Mint Action references are refreshed to the latest stable release.
Kit reports legacy controller refs when the latest release cannot run them.
Release lookup failures stop before writes. Use --dry-run to preview.

Use --mint-workflows to plan Mint Actions integration. Existing jobs need explicit
--mint-workflow, --mint-job and --mint-before-step placement.
Existing Mint workflows remain project owned. Preview with --dry-run --diff.

Use --mint to create a missing controller with the published renderer while
Mint v1 remains latest. This requires Go, a team-first schema 2 .mint.yaml and
project-owned adapters. Existing controllers remain project owned, even with
--force. This option supports --dry-run --diff.
Do not combine --mint with --mint-workflows or Mint workflow selection flags.

With a feature argument, audits only that feature's docs.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runReconcile,
}

func init() {
	reconcileCmd.Flags().BoolVar(&reconcileMint, "mint", false, "scaffold missing Mint environment controls from .mint.yaml and adapters")
	reconcileCmd.Flags().BoolVar(&reconcileOutputOnly, "output-only", false, "accepted for compatibility; reconcile always prints to stdout")
	_ = reconcileCmd.Flags().MarkHidden("output-only")
	reconcileCmd.Flags().BoolVar(&reconcileAll, "all", false, "reconcile the whole project explicitly")
	reconcileCmd.Flags().BoolVar(&reconcileIncludeFiles, "include-files", false, "accepted for compatibility; whole-project reconcile always includes Kit-managed files")
	_ = reconcileCmd.Flags().MarkHidden("include-files")
	reconcileCmd.Flags().BoolVarP(&reconcileForce, "force", "f", false, "also replace edited Kit sections and edited shipped rules")
	reconcileCmd.Flags().BoolVar(&reconcileDryRun, "dry-run", false, "preview Kit-managed file changes without writing files")
	reconcileCmd.Flags().BoolVar(&reconcileIssueTemplate, "issue-template", false, "opt in to the GitHub issue template and record issues.issue_template: true")
	reconcileCmd.Flags().BoolVar(&reconcileApplicationCard, "application-card", false, "add only the missing README application card")
	reconcileCmd.Flags().BoolVar(&reconcileDiff, "diff", false, "print planned file changes as a unified diff with --dry-run")
	reconcileCmd.Flags().StringArrayVar(&reconcileRefreshFiles, "file", nil, "limit the file migration to one Kit-managed file; repeat for multiple files")
	reconcileCmd.Flags().BoolVar(&reconcileMintWorkflows, "mint-workflows", false, "plan Mint installation in existing workflows or a safe release-state starter")
	bindMintPipelineSelection(reconcileCmd, &reconcileMintSelection)
	rootCmd.AddCommand(reconcileCmd)
}

func runReconcile(cmd *cobra.Command, args []string) error {
	if reconcileApplicationCard {
		return runApplicationCardReconcile(cmd, args)
	}
	if err := validateMintControllerOptions(reconcileMint, reconcileMintWorkflows, reconcileMintSelection); err != nil {
		return err
	}
	if (reconcileMint || reconcileMintWorkflows || mintSelectionRequested(reconcileMintSelection)) && (len(args) > 0 || len(reconcileRefreshFiles) > 0) {
		return fmt.Errorf("mint integration applies to whole-project reconcile; do not combine it with a feature or --file")
	}
	if reconcileAll && len(args) > 0 {
		return fmt.Errorf("--all cannot be used with a feature argument")
	}
	if reconcileDiff && !reconcileDryRun {
		return fmt.Errorf("--diff requires --dry-run")
	}
	if len(args) > 0 && (len(reconcileRefreshFiles) > 0 || reconcileForce) {
		return fmt.Errorf("--file and --force apply to whole-project reconcile only")
	}

	profile, err := optInProfileForPreview()
	if err != nil {
		return err
	}
	if profile != nil {
		return runProfileReconcile(cmd, profile, args, reconcileRefreshFiles)
	}
	projectRoot, err := config.FindProjectRoot()
	if err != nil {
		return err
	}
	cfg, err := config.Load(projectRoot)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	var feat *feature.Feature
	if len(args) == 1 {
		feat, err = loadFeatureWithState(cfg.SpecsPath(projectRoot), cfg, args[0])
		if err != nil {
			return fmt.Errorf("failed to resolve feature: %w", err)
		}
	}

	mintRelease, err := lookupMintActionRelease()
	if err != nil {
		return fmt.Errorf("verify latest Mint Action release (no files changed): %w", err)
	}

	var deliverySnapshot []managedFileDeliverySnapshot
	{
		opts := initRefreshOptions{mintRelease: &mintRelease, mintOnly: feat != nil, mintWorkflows: reconcileMintWorkflows || mintSelectionRequested(reconcileMintSelection), mintSelection: reconcileMintSelection, force: reconcileForce, files: reconcileRefreshFiles, mint: reconcileMint, issueTemplate: reconcileIssueTemplate, updateShippedIssueTemplate: true}
		upToDate, notes, err := reconcileHasNoChanges(projectRoot, opts)
		if err != nil {
			return err
		}
		target, err := resolveReconcileTarget(cmd.OutOrStdout(), projectRoot, reconcileDryRun, upToDate)
		if err != nil {
			return err
		}
		if feat != nil && !sameResolvedPath(target.projectRoot, projectRoot) {
			targetCfg, err := config.Load(target.projectRoot)
			if err != nil {
				return err
			}
			if _, err := loadFeatureWithState(targetCfg.SpecsPath(target.projectRoot), targetCfg, args[0]); err != nil {
				return fmt.Errorf("requested feature is unavailable in reconcile target; no workflow updates applied: %w", err)
			}
		}
		if target.current {
			if err := printAgentSkillsNotes(cmd.OutOrStdout(), notes); err != nil {
				return err
			}
			reported, err := reportSuppressedIssueTemplate(cmd.OutOrStdout(), projectRoot, opts)
			if err != nil {
				return err
			}
			if !reported {
				if err := printCurrentMintIncompleteNotes(projectRoot, opts); err != nil {
					return err
				}
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Kit-managed files are current; nothing to write."); err != nil {
					return err
				}
			}
		} else if deliverySnapshot, err = runInitRefreshWithSnapshot(target.projectRoot, initRefreshOptions{
			force:                      reconcileForce,
			issueTemplate:              reconcileIssueTemplate,
			updateShippedIssueTemplate: true,
			mintRelease:                &mintRelease,
			mintOnly:                   feat != nil,
			mint:                       reconcileMint,
			mintWorkflows:              reconcileMintWorkflows || mintSelectionRequested(reconcileMintSelection),
			mintSelection:              reconcileMintSelection,
			dryRun:                     reconcileDryRun,
			diff:                       reconcileDiff,
			files:                      reconcileRefreshFiles,
			outputOnly:                 reconcileOutputOnly,
		}); err != nil {
			return err
		}
		if target.worktree {
			printReconcileWorktreeNextSteps(cmd.OutOrStdout(), target, reconcileDryRun)
		}
		projectRoot = target.projectRoot
		if cfg, err = config.Load(projectRoot); err != nil {
			return fmt.Errorf("failed to reload config after reconcile: %w", err)
		}
		if feat != nil {
			feat, err = loadFeatureWithState(cfg.SpecsPath(projectRoot), cfg, args[0])
			if err != nil {
				return err
			}
		}
	}
	if reconcileDryRun {
		return nil
	}

	report, err := buildReconcileReport(projectRoot, cfg, feat)
	if err != nil {
		return err
	}
	report.DeliverySnapshot = deliverySnapshot
	if active, err := feature.FindActiveFeatureWithState(cfg.SpecsPath(projectRoot), cfg); err != nil {
		return fmt.Errorf("failed to resolve active feature: %w", err)
	} else if feat == nil || (active != nil && active.DirName == feat.DirName) {
		report.Findings = append(report.Findings, auditActiveFrontendRulesetAdvisory(projectRoot, active)...)
	}

	if len(report.Findings) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), report.cleanResult())
		return err
	}
	return writeReconcileFindings(cmd.OutOrStdout(), report)
}
