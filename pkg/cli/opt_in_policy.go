package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"gopkg.in/yaml.v3"
)

const profileIssuePolicyName = "issue-policy.yaml"

func profileIssuePolicyPath(p *projectprofile.Profile) string {
	return filepath.Join(p.ProjectDir, profileIssuePolicyName)
}

func readProfileIssuePolicy(p *projectprofile.Profile) ([]byte, config.IssueConfig, error) {
	path := profileIssuePolicyPath(p)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, config.IssueConfig{}, err
	}
	if !info.Mode().IsRegular() {
		return nil, config.IssueConfig{}, fmt.Errorf("profile issue policy must be a regular file: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, config.IssueConfig{}, err
	}
	var opt struct {
		Issues *config.IssueConfig `yaml:"issues"`
	}
	if err := yaml.Unmarshal(data, &opt); err != nil {
		return nil, config.IssueConfig{}, fmt.Errorf("invalid Kit profile issue policy: %w", err)
	}
	if opt.Issues == nil {
		return nil, config.IssueConfig{}, errors.New("profile issue policy is missing the issues mapping")
	}
	return data, *opt.Issues, nil
}

func loadProfileIssuePolicy(p *projectprofile.Profile) (config.IssueConfig, error) {
	source, err := sourceProfileConfig(p)
	if err != nil {
		return config.IssueConfig{}, err
	}
	if source != nil {
		return source.Issues, source.Issues.Validate()
	}
	return loadLocalProfileIssuePolicy(p)
}

func loadLocalProfileIssuePolicy(p *projectprofile.Profile) (config.IssueConfig, error) {
	_, issues, err := readProfileIssuePolicy(p)
	if errors.Is(err, os.ErrNotExist) {
		err = fmt.Errorf("profile issue policy is missing; rerun kit init with the enrolled storage mode: %w", err)
	}
	if err == nil {
		err = issues.Validate()
	}
	return issues, err
}

func initializeProfileIssuePolicy(p *projectprofile.Profile, want config.IssueConfig, explicit bool) error {
	source, err := sourceProfileConfig(p)
	if err != nil {
		return err
	}
	if source != nil {
		if explicit && !sameProfileIssuePolicy(source.Issues, want) {
			return fmt.Errorf("requested issue settings conflict with the source repository .kit.yaml")
		}
		return source.Issues.Validate()
	}
	_, existing, err := readProfileIssuePolicy(p)
	if err == nil {
		if explicit && !sameProfileIssuePolicy(existing, want) {
			return fmt.Errorf("profile issue policy already exists; use kit config set to change it")
		}
		return existing.Validate()
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := want.Validate(); err != nil {
		return err
	}
	data, err := yaml.Marshal(struct {
		Issues config.IssueConfig `yaml:"issues"`
	}{want})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(p.ProjectDir, ".kit-profile-policy-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, writeErr := tmp.Write(data)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	// Publish a complete first value without replacing another enrollment.
	if err := os.Link(tmp.Name(), profileIssuePolicyPath(p)); err != nil {
		if errors.Is(err, os.ErrExist) {
			return initializeProfileIssuePolicy(p, want, explicit)
		}
		return err
	}
	return nil
}

func requireLocalProfileIssuePolicy(p *projectprofile.Profile) error {
	if source, err := sourceProfileConfig(p); err != nil {
		return err
	} else if source != nil {
		return fmt.Errorf("issue settings are defined by the source repository .kit.yaml; use its repository delivery workflow")
	}
	return nil
}

func saveProfileIssuePolicy(ctx context.Context, p *projectprofile.Profile, before, after config.IssueConfig) error {
	release, err := p.LockIssuePolicy(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := requireLocalProfileIssuePolicy(p); err != nil {
		return err
	}
	data, existing, err := readProfileIssuePolicy(p)
	if err != nil {
		return err
	}
	if !sameProfileIssuePolicy(existing, before) {
		return errors.New("profile issue policy changed during planning; rerun kit config set")
	}
	rendered, err := config.PlanIssueConfig(data, after)
	if err != nil {
		return err
	}
	return config.ApplyIssueConfig(profileIssuePolicyPath(p), data, rendered)
}

func loadOptInConfig(p *projectprofile.Profile) (*config.Config, error) {
	cfg, err := config.Load(p.ArtifactRoot)
	if err != nil {
		return nil, err
	}
	findings, err := applyProfileConfig(p, cfg)
	if err != nil {
		return nil, err
	}
	for _, finding := range findings {
		if finding.Field == "shell.command" && finding.Severity == config.FindingError {
			return nil, errors.New(finding.Message)
		}
	}
	return cfg, nil
}

func applyProfileConfig(p *projectprofile.Profile, cfg *config.Config) ([]config.Finding, error) {
	if err := validateProfilePlanConfig(cfg); err != nil {
		return nil, err
	}
	cfg.SetWorkingSpecsRoot(p.WorkingRoot)
	source, inspection, err := inspectSourceProfileConfig(p)
	if err != nil {
		return nil, err
	}
	if source == nil {
		cfg.Issues, err = loadLocalProfileIssuePolicy(p)
		return nil, err
	}
	if err := source.Issues.Validate(); err != nil {
		return nil, err
	}
	cfg.Issues = source.Issues
	if source.AWS != nil {
		cfg.AWS = source.AWS
	}
	if len(source.Shell.Command) > 0 {
		cfg.Shell = source.Shell
	}
	if source.SourceFileLineLimit > 0 && (cfg.SourceFileLineLimit == 0 || source.SourceFileLineLimit < cfg.SourceFileLineLimit) {
		cfg.SourceFileLineLimit = source.SourceFileLineLimit
	}
	if source.Health != nil && source.Health.Managed != nil {
		cfg.Health = source.Health
	}
	var findings []config.Finding
	for _, finding := range inspection.Findings {
		if finding.Field == "shell.command" || strings.HasPrefix(finding.Field, "aws.") {
			finding.Repairable = false // Source-owned settings require repository edits.
			findings = append(findings, finding)
		}
	}
	return findings, nil
}

func sourceProfileConfig(p *projectprofile.Profile) (*config.Config, error) {
	cfg, _, err := inspectSourceProfileConfig(p)
	return cfg, err
}

func inspectSourceProfileConfig(p *projectprofile.Profile) (*config.Config, config.Inspection, error) {
	path := filepath.Join(p.SourceRoot, config.ConfigFileName)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, config.Inspection{}, nil
	}
	if err != nil {
		return nil, config.Inspection{}, err
	}
	if !info.Mode().IsRegular() {
		return nil, config.Inspection{}, fmt.Errorf("source repository .kit.yaml must be a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, config.Inspection{}, err
	}
	return config.ParseForRepositoryWrite(data)
}

func effectiveProfileIssuePolicyPath(p *projectprofile.Profile) string {
	path := filepath.Join(p.SourceRoot, config.ConfigFileName)
	if config.Exists(p.SourceRoot) {
		return path
	}
	return profileIssuePolicyPath(p)
}

func sameProfileIssuePolicy(a, b config.IssueConfig) bool {
	return a.EffectiveProvider() == b.EffectiveProvider() &&
		a.Linear == b.Linear && a.IssueTemplateEnabled() == b.IssueTemplateEnabled()
}
