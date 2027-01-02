package cli

import (
	"context"
	"fmt"
	"slices"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/feature"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func runProfileReconcile(cmd *cobra.Command, profile *projectprofile.Profile, args, files []string) error {
	if reconcileMint || reconcileMintWorkflows || mintSelectionRequested(reconcileMintSelection) || reconcileIssueTemplate {
		return fmt.Errorf("edit workflow and issue template files in the normal repository workflow")
	}
	out := cmd.OutOrStdout()
	project := commandProject{artifactRoot: profile.ArtifactRoot, sourceRoot: profile.SourceRoot, profile: profile}
	if len(args) == 0 {
		if err := reconcileProfileArtifacts(cmd, profile, files); err != nil {
			return err
		}
		if reconcileDryRun {
			return nil
		}
	}
	if err := checkProfileArtifactConfig(profile); err != nil {
		return err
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

func reconcileProfileArtifacts(cmd *cobra.Command, profile *projectprofile.Profile, files []string) error {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	plan, err := planProfileReconcile(ctx, profile, files)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "Kit profile storage: %s\n", profile.ArtifactRoot); err != nil {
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
	if err := profile.EnsureStorage(); err != nil {
		return err
	}
	release, err := lockProfileArtifactMutation(ctx, profile)
	if err != nil {
		return err
	}
	defer release()
	// Verify that the plan still matches the shared artifacts before writing.
	current, err := planProfileReconcile(ctx, profile, files)
	if err != nil {
		return err
	}
	if !slices.Equal(profileRefreshSnapshot(plan.changes), profileRefreshSnapshot(current.changes)) {
		return fmt.Errorf("profile changed after planning; rerun kit reconcile")
	}
	return applyInitRefreshFileChangesAtomically(current.changes)
}

func planProfileReconcile(ctx context.Context, profile *projectprofile.Profile, files []string) (*initRefreshPlan, error) {
	opts := initRefreshOptions{profile: true, dryRun: reconcileDryRun, force: reconcileForce, files: files}
	if config.Exists(profile.ArtifactRoot) {
		return buildInitRefreshPlan(ctx, profile.ArtifactRoot, opts)
	}
	seed, err := profileBootstrapSeed(profile)
	if err != nil {
		return nil, err
	}
	if len(files) > 0 {
		targetOpts := opts
		targetOpts.seed = seed
		if _, err := buildInitRefreshPlan(ctx, profile.ArtifactRoot, targetOpts); err != nil {
			return nil, err
		}
		// The targeted planner may record managed paths on the seed.
		seed, err = profileBootstrapSeed(profile)
		if err != nil {
			return nil, err
		}
	}
	plan, err := buildInitRefreshPlan(ctx, profile.ArtifactRoot, initRefreshOptions{
		profile: true, dryRun: reconcileDryRun, seed: seed,
	})
	if err != nil {
		return nil, err
	}
	plan.changes = profileBootstrapChanges(plan.changes)
	plan.notes = append(plan.notes, "The profile configuration is missing. The plan includes the complete profile bootstrap.")
	return plan, nil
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
