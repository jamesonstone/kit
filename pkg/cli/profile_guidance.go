package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func init() {
	profileCmd := &cobra.Command{
		Use: "profile", Short: "Use guidance from an opted-in Kit project profile",
	}
	profileCmd.AddCommand(&cobra.Command{
		Use: "guidance", Short: "Print Kit guidance and storage paths for this source checkout",
		Args: cobra.NoArgs, RunE: runProfileGuidance,
	})
	rootCmd.AddCommand(profileCmd)
}

func runProfileGuidance(cmd *cobra.Command, _ []string) error {
	p, err := resolveOptInProfile()
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("this checkout has no Kit profile; use kit init --uncommitted or kit init --external to opt in")
	}
	cfg, err := loadOptInConfig(p)
	if err != nil {
		return err
	}
	entries := instructionFiles(cfg)
	if len(entries) == 0 {
		return fmt.Errorf("the Kit profile has no configured agent entry file")
	}
	entry := filepath.Join(p.ArtifactRoot, filepath.FromSlash(entries[0]))
	canonical, err := os.ReadFile(entry)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	_, err = fmt.Fprintf(out, `# Kit project profile

- Source checkout: %s
- Storage mode: %s
- Project guidance: %s
- Contextual rules: %s
- Application card: %s
- Working specs: %s
- Issue provider: %s
- Issue settings: %s

Apply the canonical contract below with these storage bindings. Resolve Kit-owned
guidance and memory paths in the Kit artifact directory. Read any existing policies
from the source checkout and keep its requirements and GitHub protections in force.
Run Kit and Git commands from the source checkout. Kit may provision its selected
profile storage in the primary checkout. Product changes still follow the standard
linked-worktree delivery workflow. Read the project’s verified
issue settings at the path above before routing issue work.

Create or update the application card in Kit storage using the contract’s existing
fields and evidence requirements. Keep Kit artifacts out of the Git index and PR
diff. After a PR is ready for review, run kit archive snapshot with its PR number
and the feature slug if needed. Refresh the snapshot when its revision changes.
After GitHub confirms the merge, run kit archive finalize and verify retrieval
before cleaning up a worktree that holds the only working spec. If archival
cannot be verified, keep the working lane.

%s
`, p.SourceRoot, p.Mode, entry, filepath.Join(p.ArtifactRoot, rulesetDirRelPath),
		filepath.Join(p.ArtifactRoot, readmePath), cfg.SpecsPath(p.ArtifactRoot), cfg.Issues.EffectiveProvider(),
		effectiveProfileIssuePolicyPath(p), canonical)
	return err
}
