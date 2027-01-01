package cli

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/jamesonstone/kit/v3/internal/config"
)

func repositoryOnlyScaffoldPaths() []string {
	return []string{
		gitignorePath, envPath, envrcPath, makefilePath, codeRabbitConfigPath,
		pullRequestTemplatePath, issueTemplatePath, applicationCardWorkflowPath,
		autoAssignWorkflowPath,
	}
}

func validateProfilePlanConfig(cfg *config.Config) error {
	if cfg.AgentSkills.IsEnabled() && len(cfg.AgentSkills.LinkRoots) > 0 {
		return fmt.Errorf("use repository mode for Agent Skills discovery roots")
	}
	paths := append([]string{cfg.SpecsDir, cfg.ConstitutionPath}, instructionFiles(cfg)...)
	for _, path := range paths {
		if !filepath.IsLocal(path) || filepath.Clean(path) == "." {
			return fmt.Errorf("profile artifact path %q must name a location inside Kit storage", path)
		}
	}
	return nil
}

func planRefreshReadmeFileForProject(
	root string, cfg *config.Config, targets map[string]bool, profile bool,
) (*initRefreshFileChange, error) {
	if !profile {
		return planRefreshReadmeFile(root, cfg, targets)
	}
	if !initRefreshTargetMatches(targets, readmePath) {
		return nil, nil
	}
	name := filepath.Base(root)
	if cfg.GitHub.Repository != "" {
		name = path.Base(cfg.GitHub.Repository)
	}
	change, err := planApplicationCardForName(root, name)
	if err != nil {
		return nil, err
	}
	return &change, nil
}

// Repository scaffolds target a source checkout. Profile refreshes update only
// the guidance and application card in Kit's private artifact directory.
func planRepositoryScaffolds(
	projectRoot string, opts initRefreshOptions, cfg *config.Config, targets map[string]bool,
) ([]initRefreshFileChange, []string, error) {
	var changes []initRefreshFileChange
	var notes []string
	scaffoldChanges, err := planRefreshInitScaffoldFiles(projectRoot, opts, cfg, targets)
	if err != nil {
		return nil, nil, err
	}
	changes = append(changes, scaffoldChanges...)
	if opts.mintWorkflows || mintSelectionRequested(opts.mintSelection) {
		if err := appendMintPipelinePlan(projectRoot, opts.mintSelection, &changes, &notes); err != nil {
			return nil, nil, err
		}
	}
	if opts.mint {
		change, err := planMintWorkflow(projectRoot, opts.mintRelease)
		if err != nil {
			return nil, nil, err
		}
		changes = append(changes, *change)
	}
	changes, notes, err = refreshPlannedMintActions(projectRoot, opts.mintRelease, changes, notes)
	if err != nil {
		return nil, nil, err
	}

	return changes, notes, nil
}
