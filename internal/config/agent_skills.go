package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// AgentSkillsConfig opts a repository into local Agent Skills checks and scaffolding.
type AgentSkillsConfig struct {
	Enabled   bool     `yaml:"enabled"`
	LinkRoots []string `yaml:"link_roots,omitempty"`
}

func (c *AgentSkillsConfig) IsEnabled() bool {
	return c != nil && c.Enabled
}

func (c *AgentSkillsConfig) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("agent_skills must be a mapping")
	}
	if usesYAMLInheritance(node) {
		// Check alias expansion limits before resolving nodes without coercion.
		var expanded map[string]any
		if err := node.Decode(&expanded); err != nil {
			return err
		}
		resolved, err := resolveConfigYAML(node, make(map[*yaml.Node]bool))
		if err != nil {
			return err
		}
		node = resolved
	}

	var raw struct {
		Enabled   yaml.Node `yaml:"enabled"`
		LinkRoots yaml.Node `yaml:"link_roots"`
	}
	if err := node.Decode(&raw); err != nil {
		return err
	}
	var parsed AgentSkillsConfig
	if raw.Enabled.Kind != 0 && raw.Enabled.ShortTag() != "!!null" {
		if raw.Enabled.Kind != yaml.ScalarNode || raw.Enabled.ShortTag() != "!!bool" {
			return fmt.Errorf("agent_skills.enabled must be a boolean")
		}
		if err := raw.Enabled.Decode(&parsed.Enabled); err != nil {
			return err
		}
	}
	if raw.LinkRoots.Kind != 0 && raw.LinkRoots.ShortTag() != "!!null" {
		if raw.LinkRoots.Kind != yaml.SequenceNode {
			return fmt.Errorf("agent_skills.link_roots must be a list of strings")
		}
		for i, root := range raw.LinkRoots.Content {
			if root.Kind != yaml.ScalarNode || root.ShortTag() != "!!str" {
				return fmt.Errorf("agent_skills.link_roots entry %d must be a string", i+1)
			}
			parsed.LinkRoots = append(parsed.LinkRoots, root.Value)
		}
	}
	*c = parsed
	return nil
}
