package cli

import (
	"fmt"

	"github.com/jamesonstone/kit/v3/internal/feature"
	"github.com/spf13/cobra"
)

func runProfileReconcile(cmd *cobra.Command, args, files []string) error {
	if reconcileMint || reconcileMintWorkflows || mintSelectionRequested(reconcileMintSelection) || reconcileIssueTemplate {
		return fmt.Errorf("edit workflow and issue template files in the normal repository workflow")
	}
	out := cmd.OutOrStdout()
	project, err := findCommandProject(!reconcileDryRun && len(args) == 0)
	if err != nil {
		return err
	}
	if project.profile == nil {
		return fmt.Errorf("kit profile is no longer available for this worktree")
	}
	if !reconcileDryRun && len(args) == 0 {
		release, err := lockProfileArtifactMutation(cmd.Context(), project.profile)
		if err != nil {
			return err
		}
		defer release()
	}
	cfg, err := project.load()
	if err != nil {
		return err
	}

	var feat *feature.Feature
	if len(args) > 0 {
		feat, err = loadFeatureWithState(cfg.SpecsPath(project.artifactRoot), cfg, args[0])
		if err != nil {
			return err
		}
	} else {
		plan, err := buildInitRefreshPlan(cmd.Context(), project.artifactRoot, initRefreshOptions{
			profile: true, dryRun: reconcileDryRun, force: reconcileForce, files: files,
		})
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Kit profile storage: %s\n", project.artifactRoot); err != nil {
			return err
		}
		if err := printPrewritePlan(out, plan.changes, nil); err != nil {
			return err
		}
		for _, note := range plan.notes {
			if _, err := fmt.Fprintln(out, "Note: "+note); err != nil {
				return err
			}
		}
		if reconcileDryRun {
			if reconcileDiff {
				_, err = fmt.Fprint(out, renderInitRefreshDiff(plan.changes))
			}
			return err
		}
		if err := applyInitRefreshFileChangesAtomically(plan.changes); err != nil {
			return err
		}
		cfg, err = project.load()
		if err != nil {
			return err
		}
	}
	if reconcileDryRun {
		return nil
	}

	report, err := buildReconcileReportForRoots(project.artifactRoot, project.sourceRoot, cfg, feat, true)
	if err != nil {
		return err
	}
	active, err := feature.FindActiveFeatureWithState(cfg.SpecsPath(project.artifactRoot), cfg)
	if err != nil {
		return err
	}
	if feat == nil || (active != nil && active.DirName == feat.DirName) {
		report.Findings = append(report.Findings, auditActiveFrontendRulesetAdvisory(project.artifactRoot, active)...)
	}
	if len(report.Findings) > 0 {
		return writeReconcileFindings(out, report)
	}
	_, err = fmt.Fprintln(out, report.cleanResult())
	return err
}

// Profile drift is measured in Kit storage. Git's ignore status is only
// relevant for delivery from a repository-backed project.
func profileRefreshChanges(changes []initRefreshFileChange) []initRefreshFileChange {
	var actionable []initRefreshFileChange
	for _, change := range changes {
		if change.result != instructionFileSkipped {
			actionable = append(actionable, change)
		}
	}
	return actionable
}

func profileRefreshSnapshot(changes []initRefreshFileChange) []managedFileDeliverySnapshot {
	var snapshot []managedFileDeliverySnapshot
	for _, change := range profileRefreshChanges(changes) {
		snapshot = append(snapshot, snapshotFileChange(change, normalizeManagedFileDeliveryPath(change.relativePath)))
	}
	return snapshot
}
