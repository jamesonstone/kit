package config

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAgentSkillsUsesRepositoryConfigOnly(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	writeGlobalTestConfig(t, filepath.Join(xdg, "kit"), `defaults: &defaults
  agent_skills:
    enabled: true
    link_roots: [.global/skills]
<<: *defaults
`)

	cases := []struct {
		name    string
		repo    string
		enabled bool
		roots   []string
	}{
		{name: "omitted", repo: "schema_version: 2\n"},
		{name: "legacy", repo: "skills_dir: legacy-skills\n"},
		{name: "disabled", repo: "agent_skills: {enabled: false, link_roots: [.saved/skills]}\n", roots: []string{".saved/skills"}},
		{name: "roots without opt-in", repo: "agent_skills: {link_roots: [.saved/skills]}\n", roots: []string{".saved/skills"}},
		{name: "enabled without links", repo: "agent_skills: {enabled: true}\n", enabled: true},
		{name: "enabled with links", repo: "agent_skills: {enabled: true, link_roots: [.host/skills]}\n", enabled: true, roots: []string{".host/skills"}},
		{name: "repository alias", repo: "paths: &paths [.host/skills]\nagent_skills: {enabled: true, link_roots: *paths}\n", enabled: true, roots: []string{".host/skills"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, _, err := ParseWithGlobalDefaults([]byte(tc.repo))
			if err != nil {
				t.Fatal(err)
			}
			if cfg.AgentSkills.IsEnabled() != tc.enabled {
				t.Fatalf("agent skills config = %#v, want enabled = %v", cfg.AgentSkills, tc.enabled)
			}
			var roots []string
			if cfg.AgentSkills != nil {
				roots = cfg.AgentSkills.LinkRoots
			}
			if !slices.Equal(roots, tc.roots) {
				t.Fatalf("link roots = %v, want %v", roots, tc.roots)
			}
		})
	}
}

func TestAgentSkillsConfigRejectsCoercedTypes(t *testing.T) {
	cases := []struct {
		settings   string
		diagnostic string
	}{
		{"true", "agent_skills must be a mapping"},
		{"{enabled: yes}", "agent_skills.enabled must be a boolean"},
		{"{enabled: 'true'}", "agent_skills.enabled must be a boolean"},
		{"{link_roots: .host/skills}", "agent_skills.link_roots must be a list of strings"},
		{"{link_roots: [123]}", "agent_skills.link_roots entry 1 must be a string"},
		{"{link_roots: [null]}", "agent_skills.link_roots entry 1 must be a string"},
		{"{enabled: true, enabled: false}", "already defined"},
	}
	for _, tc := range cases {
		t.Run(tc.settings, func(t *testing.T) {
			_, _, err := ParseForRepositoryWrite([]byte("agent_skills: " + tc.settings + "\n"))
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("parse error = %v, want %q", err, tc.diagnostic)
			}
		})
	}
}
