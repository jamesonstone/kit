package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
)

// commandProject keeps artifact storage distinct from the source being
// validated. An ordinary project uses the same directory for both.
type commandProject struct {
	artifactRoot string
	sourceRoot   string
	profile      *projectprofile.Profile
}

func findCommandProject(write bool) (commandProject, error) {
	resolve := optInProfileForPreview
	if write {
		resolve = resolveOptInProfile
	}
	profile, err := resolve()
	if err != nil {
		return commandProject{}, err
	}
	if profile == nil {
		root, err := config.FindProjectRoot()
		return commandProject{artifactRoot: root, sourceRoot: root}, err
	}
	if err := checkProfileArtifactConfig(profile); err != nil {
		return commandProject{}, err
	}
	return commandProject{artifactRoot: profile.ArtifactRoot, sourceRoot: profile.SourceRoot, profile: profile}, nil
}

func checkProfileArtifactConfig(profile *projectprofile.Profile) error {
	path := filepath.Join(profile.ArtifactRoot, config.ConfigFileName)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return fmt.Errorf("kit profile guidance is missing for this worktree; run kit reconcile to initialize it")
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("kit profile configuration must be a regular file: %s", path)
	}
	return nil
}

func (p commandProject) load() (*config.Config, error) {
	if p.profile == nil {
		return config.Load(p.artifactRoot)
	}
	cfg, err := loadOptInConfig(p.profile)
	if err != nil {
		return nil, err
	}
	source, err := sourceProfileConfig(p.profile)
	if err != nil {
		return nil, err
	}
	if source != nil && source.Health != nil && source.Health.Managed != nil {
		cfg.Health = source.Health
	}
	return cfg, nil
}
