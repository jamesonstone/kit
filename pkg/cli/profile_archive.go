package cli

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/jamesonstone/kit/v3/internal/feature"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/jamesonstone/kit/v3/internal/specarchive"
	"github.com/spf13/cobra"
)

func init() {
	archive := &cobra.Command{
		Use: "archive", Short: "Preserve and retrieve specs for Kit project profiles",
		Long: `Store verified pull request specs in the opted-in project's local archive.
Snapshot the working spec when the PR is ready for review and after updates.
Finalize after GitHub confirms the merge, before cleaning up the working lane.
Read from any linked worktree of the enrolled clone.`,
	}
	archive.AddCommand(
		&cobra.Command{
			Use: "snapshot <pr> [feature]", Short: "Save the current spec for the verified pull request revision",
			Args: cobra.RangeArgs(1, 2), RunE: runArchiveSnapshot,
		},
		&cobra.Command{
			Use: "finalize <pr>", Short: "Archive the snapshot for a GitHub-confirmed merge",
			Args: cobra.ExactArgs(1), RunE: runArchiveFinalize,
		},
		&cobra.Command{
			Use: "read <pr|merge-commit>", Short: "Print archived Markdown by PR number or full merge commit",
			Args: cobra.ExactArgs(1), RunE: runArchiveRead,
		},
	)
	rootCmd.AddCommand(archive)
}

func openProfileArchive() (*projectprofile.Profile, *specarchive.Store, error) {
	p, err := optInProfileForPreview()
	if err != nil {
		return nil, nil, err
	}
	if p == nil {
		return nil, nil, fmt.Errorf("kit archive requires an opted-in Kit project profile")
	}
	store, err := specarchive.Open(p.ProjectDir, p.Repo, p.ProjectID)
	return p, store, err
}

func archivePRNumber(value string) (int, error) {
	number, err := strconv.Atoi(value)
	if err != nil || number < 1 || strconv.Itoa(number) != value {
		return 0, fmt.Errorf("expected a positive pull request number")
	}
	return number, nil
}

func runArchiveSnapshot(cmd *cobra.Command, args []string) error {
	number, err := archivePRNumber(args[0])
	if err != nil {
		return err
	}
	p, store, err := openProfileArchive()
	if err != nil {
		return err
	}
	cfg, err := loadOptInConfig(p)
	if err != nil {
		return err
	}
	specs := cfg.SpecsPath(p.ArtifactRoot)
	var selected *feature.Feature
	if len(args) == 2 {
		selected, err = loadFeatureWithState(specs, cfg, args[1])
	} else {
		var all []feature.Feature
		all, err = feature.ListFeaturesWithState(specs, cfg)
		if err == nil && len(all) != 1 {
			return fmt.Errorf("expected one working spec in this lane; pass the feature name explicitly")
		}
		if err == nil {
			selected = &all[0]
		}
	}
	if err != nil {
		return err
	}
	path := filepath.Join(selected.Path, "SPEC.md")
	rel, err := filepath.Rel(specs, path)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("working spec is outside the profile specs directory")
	}
	if err := store.Snapshot(cmd.Context(), p.SourceRoot, number, path); err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Saved spec snapshot for PR #%d.\n", number)
	return err
}

func runArchiveFinalize(cmd *cobra.Command, args []string) error {
	number, err := archivePRNumber(args[0])
	if err != nil {
		return err
	}
	p, store, err := openProfileArchive()
	if err != nil {
		return err
	}
	record, err := store.Archive(cmd.Context(), p.SourceRoot, number)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Archived spec for PR #%d at merge commit %s.\n%s\n", record.PR, record.MergeOID, record.Path)
	return err
}

func runArchiveRead(cmd *cobra.Command, args []string) error {
	_, store, err := openProfileArchive()
	if err != nil {
		return err
	}
	record, err := store.Lookup(args[0])
	if err != nil {
		return err
	}
	_, err = cmd.OutOrStdout().Write(record.Markdown)
	return err
}
