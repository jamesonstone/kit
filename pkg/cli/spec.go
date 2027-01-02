package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/document"
	"github.com/jamesonstone/kit/v3/internal/feature"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/jamesonstone/kit/v3/internal/templates"
)

var specCmd = &cobra.Command{
	Use:   "spec [feature]",
	Short: "Create or adopt a living V3 feature specification",
	Long: `Create or adopt repository-backed feature memory.

Native agent planning owns research, clarification, design, and implementation
planning. Kit creates the durable place where the accepted plan, material
decisions, discoveries, validation, outcome, and repository-memory curation
survive after the agent session.

New specifications use the V3 contract. Existing V1 and V2 specifications
remain readable and are never mechanically rewritten.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runNativePlanSpec,
}

func init() {
	rootCmd.AddCommand(specCmd)
}

func runNativePlanSpec(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("feature name required: use `kit spec <feature>`")
	}

	profile, err := resolveOptInProfile()
	if err != nil {
		return err
	}
	projectRoot, cfg, err := specProjectConfig(profile)
	if err != nil {
		return err
	}
	specsDir := cfg.SpecsPath(projectRoot)
	if err := os.MkdirAll(specsDir, 0o755); err != nil {
		return err
	}

	feat, created, err := ensureWorkingSpec(profile, cfg, projectRoot, specsDir, args[0])
	if err != nil {
		return err
	}
	feature.ApplyLifecycleState(feat, cfg)

	specPath := filepath.Join(feat.Path, "SPEC.md")
	specCreated := false
	if !document.Exists(specPath) {
		content := templates.BuildSpecArtifactForFeature(document.FeatureMetadataFromDir(feat.DirName))
		if err := document.Write(specPath, content); err != nil {
			return fmt.Errorf("create SPEC.md: %w", err)
		}
		specCreated = true
	}

	doc, err := document.ParseFile(specPath, document.TypeSpec)
	if err != nil {
		return err
	}
	workflowVersion := 0
	if doc.Metadata != nil {
		workflowVersion = doc.Metadata.WorkflowVersion
	}

	action := "adopted"
	if created || specCreated {
		action = "created"
	}
	out := cmd.OutOrStdout()
	relativePath, err := filepath.Rel(projectRoot, specPath)
	if err != nil {
		relativePath = specPath
	}
	if profile != nil {
		relativePath = specPath
	}
	if _, err := fmt.Fprintf(out, "Specification %s: %s\n", action, filepath.ToSlash(relativePath)); err != nil {
		return err
	}
	if workflowVersion != document.WorkflowVersionV3 {
		if _, err := fmt.Fprintf(out, "Compatibility: preserved workflow_version %d without rewriting it. Migration requires semantic curation.\n", workflowVersion); err != nil {
			return err
		}
	}
	specDisplay := "docs/specs/" + feat.DirName + "/SPEC.md"
	if profile != nil {
		specDisplay = filepath.ToSlash(specPath)
	}
	if _, err := fmt.Fprintf(out, "Next: plan natively and keep material decisions, validation, and outcome current in %s.\n", specDisplay); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Managed guidance: run `kit status` and follow any Kit-managed refresh action before implementation.")
	return err
}

func specProjectConfig(profile *projectprofile.Profile) (string, *config.Config, error) {
	if profile != nil {
		cfg, err := loadOptInConfig(profile)
		return profile.ArtifactRoot, cfg, err
	}
	root, err := config.FindProjectRoot()
	if err != nil {
		return "", nil, fmt.Errorf("kit project not initialized: run `kit init` before `kit spec`: %w", err)
	}
	cfg, err := config.Load(root)
	return root, cfg, err
}

func ensureWorkingSpec(profile *projectprofile.Profile, cfg *config.Config, projectRoot, specsDir, ref string) (*feature.Feature, bool, error) {
	if profile != nil {
		return feature.EnsureExistsWithSequence(cfg, specsDir, ref, profile.ProjectDir)
	}
	return feature.EnsureExists(cfg, projectRoot, specsDir, ref)
}
