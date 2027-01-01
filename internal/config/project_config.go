package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

func (c *Config) UpsertRegistryArtifact(artifact RegistryArtifact) {
	if c == nil || artifact.Kind == "" || artifact.Slug == "" {
		return
	}
	if c.Registry.SchemaVersion == 0 {
		c.Registry.SchemaVersion = 1
	}
	for i := range c.Registry.Artifacts {
		if c.Registry.Artifacts[i].Kind == artifact.Kind && c.Registry.Artifacts[i].Slug == artifact.Slug {
			c.Registry.Artifacts[i] = artifact
			c.sortRegistryArtifacts()
			return
		}
	}
	c.Registry.Artifacts = append(c.Registry.Artifacts, artifact)
	c.sortRegistryArtifacts()
}

func (c *Config) sortRegistryArtifacts() {
	sort.SliceStable(c.Registry.Artifacts, func(i, j int) bool {
		if c.Registry.Artifacts[i].Kind != c.Registry.Artifacts[j].Kind {
			return c.Registry.Artifacts[i].Kind < c.Registry.Artifacts[j].Kind
		}
		return c.Registry.Artifacts[i].Slug < c.Registry.Artifacts[j].Slug
	})
}

// FindProjectRoot traverses upward from the current directory to find .kit.yaml.
// Returns the directory containing .kit.yaml, or an error if not found.
func FindProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}

	for {
		configPath := filepath.Join(dir, ConfigFileName)
		if _, err := os.Stat(configPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// reached filesystem root
			return "", fmt.Errorf("%s not found. Run 'kit init' to initialize a project", ConfigFileName)
		}
		dir = parent
	}
}

// Load reads and parses the .kit.yaml from the given project root.
func Load(projectRoot string) (*Config, error) {
	cfg, inspection, err := LoadWithInspection(projectRoot)
	if err == nil && inspection.SchemaState == SchemaStateNewer {
		return nil, fmt.Errorf("%s", inspection.Findings[0].Message)
	}
	if err == nil {
		err = cfg.Issues.Validate()
	}
	if err == nil {
		err = inspection.workLedgerFormatError()
	}
	if err == nil {
		err = cfg.WorkLedger.Validate()
	}
	if err == nil {
		err = cfg.Shell.Validate()
	}
	return cfg, err
}

// LoadOrDefault attempts to load config from project root, returns default if not found.
func LoadOrDefault(projectRoot string) *Config {
	cfg, err := Load(projectRoot)
	if err != nil {
		return Default()
	}
	return cfg
}

// Save writes the config to .kit.yaml in the given project root.
func Save(projectRoot string, cfg *Config) error {
	configPath := filepath.Join(projectRoot, ConfigFileName)

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", ConfigFileName, err)
	}

	return nil
}

// Exists checks if .kit.yaml exists in the given directory.
func Exists(dir string) bool {
	configPath := filepath.Join(dir, ConfigFileName)
	_, err := os.Stat(configPath)
	return err == nil
}

// SpecsPath returns the absolute path to the specs directory.
func (c *Config) SpecsPath(projectRoot string) string {
	if c.workingSpecsRoot != "" {
		projectRoot = c.workingSpecsRoot
	}
	return filepath.Join(projectRoot, c.SpecsDir)
}

// SetWorkingSpecsRoot separates mutable specs from shared project profile
// artifacts. The runtime path is never serialized to project configuration.
func (c *Config) SetWorkingSpecsRoot(root string) {
	c.workingSpecsRoot = root
}

// ConstitutionAbsPath returns the absolute path to the constitution file.
func (c *Config) ConstitutionAbsPath(projectRoot string) string {
	return filepath.Join(projectRoot, c.ConstitutionPath)
}
