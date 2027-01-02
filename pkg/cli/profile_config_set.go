package cli

import (
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func runProfileConfigSet(cmd *cobra.Command, profile *projectprofile.Profile) error {
	before, err := loadProfileIssuePolicy(profile)
	if err != nil {
		return err
	}
	after, err := desiredIssueConfig(cmd, before)
	if err != nil {
		return err
	}
	dry, _ := cmd.Flags().GetBool("dry-run")
	changed := !sameProfileIssuePolicy(before, after)
	if changed {
		if err := requireLocalProfileIssuePolicy(profile); err != nil {
			return err
		}
	}
	if changed && !dry {
		if err := saveProfileIssuePolicy(cmd.Context(), profile, before, after); err != nil {
			return err
		}
	}
	return writeConfigSetReport(cmd, configSetReport{
		Target: profile.SourceRoot, TargetNotice: "Kit issue policy: " + effectiveProfileIssuePolicyPath(profile),
		DryRun: dry, Changed: changed, Issues: after, BranchPrefix: after.BranchPrefix(),
		Next: []string{"kit profile guidance"},
	})
}
