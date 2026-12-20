package cli

import (
	"errors"
	"path/filepath"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/worktreeprep"
	"github.com/spf13/cobra"
)

func init() {
	configCmd.AddCommand(&cobra.Command{
		Use:   "worktree-env <repository> <worktree> [<repository> <worktree> ...]",
		Short: "Prepare trusted worktree environments",
		Long: "Grant native direnv approval to a registered worktree with a loader matching\n" +
			"the operator's kit/direnv-trust.json policy: an exact SHA-256 pin or explicit\n" +
			"native approval of the linked primary loader (source-approved). Paths are paired\n" +
			"as primary checkout and selected worktree. Unenrolled repositories are skipped.\n" +
			"For manual fallback (unsupported direnv version, legacy store, or separate loader),\n" +
			"remove only that clone's source-approved entry before reviewing and approving\n" +
			"the loader with native direnv. Leave other entries and checksum pins unchanged.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 || len(args)%2 != 0 {
				return errors.New("pass one or more primary checkout and worktree path pairs")
			}
			for _, path := range args {
				if !filepath.IsAbs(path) {
					return errors.New("repository and worktree paths must be absolute")
				}
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          runWorktreeEnv,
	})
}

func runWorktreeEnv(command *cobra.Command, args []string) error {
	configPath, err := config.GlobalConfigPath()
	if err != nil {
		return err
	}
	targets := make([]worktreeprep.DirenvTarget, 0, len(args)/2)
	for i := 0; i < len(args); i += 2 {
		targets = append(targets, worktreeprep.DirenvTarget{Repository: args[i], Worktree: args[i+1]})
	}
	return worktreeprep.New().PrepareDirenv(command.Context(), filepath.Join(filepath.Dir(configPath), "direnv-trust.json"), targets)
}
