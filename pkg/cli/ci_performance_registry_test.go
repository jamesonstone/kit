package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/templates"
)

const ciPerformanceRoute = "- Authoring, auditing, or optimizing CI/CD workflows or test runner performance: `ci-performance.md`.\n"

func ciPerformanceRule(t *testing.T) registryRuleset {
	t.Helper()
	registry, err := embeddedRulesetRegistry(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range registry {
		if rule.Slug == "ci-performance" {
			return rule
		}
	}
	t.Fatal("ci-performance is not shipped")
	return registryRuleset{}
}

func assertCIPerformanceInstalled(t *testing.T, root string, rule registryRuleset) {
	t.Helper()
	if got := readFile(t, filepath.Join(root, rulesetTarget(rule.Slug))); got != rule.Content {
		t.Fatal("installed ci-performance differs from the embedded rule")
	}
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	artifact, ok := cfg.RegistryArtifact(rulesetKind, rule.Slug)
	if !ok || artifact.State != registryArtifactStateManaged || artifact.InstalledHash != rule.NormalizedHash {
		t.Fatalf("ci-performance registry state = %#v", artifact)
	}
	for _, path := range instructionFiles(cfg) {
		content := readFile(t, filepath.Join(root, path))
		if !strings.Contains(content, templates.UniversalContractBlock()) || !strings.Contains(content, ciPerformanceRoute) {
			t.Errorf("%s lacks current ci-performance routing", path)
		}
	}
}

func TestCIPerformanceInstallsByDefaultAcrossGenerations(t *testing.T) {
	setupMigrationEnvironment(t)
	rule := ciPerformanceRule(t)
	if rule.Metadata.RegistryScope != rulesetRegistryScopeDownstream {
		t.Fatal("ci-performance must be a default downstream rule")
	}
	t.Run("init", func(t *testing.T) {
		assertCIPerformanceInstalled(t, freshInitProject(t), rule)
	})
	t.Run("reconcile current without newly shipped rule", func(t *testing.T) {
		root := freshInitProject(t)
		if err := os.Remove(filepath.Join(root, rulesetTarget(rule.Slug))); err != nil {
			t.Fatal(err)
		}
		cfg := loadMigratedConfig(t, root)
		var artifacts []config.RegistryArtifact
		for _, artifact := range cfg.Registry.Artifacts {
			if artifact.Slug != rule.Slug {
				artifacts = append(artifacts, artifact)
			}
		}
		cfg.Registry.Artifacts = artifacts
		if err := config.Save(root, cfg); err != nil {
			t.Fatal(err)
		}
		for _, path := range instructionFiles(cfg) {
			file := filepath.Join(root, path)
			writeFile(t, file, strings.ReplaceAll(readFile(t, file), ciPerformanceRoute, ""))
		}
		commitMigrationFixture(t, root)
		migrateProject(t, root, false)
		assertCIPerformanceInstalled(t, root, rule)
		if changes := plannedChanges(t, root); len(changes) != 0 {
			t.Fatalf("second reconcile plans changes: %v", changes)
		}
	})
	for _, generation := range migrationFixtures {
		t.Run("reconcile "+generation, func(t *testing.T) {
			root := copyMigrationFixture(t, generation, nil)
			migrateProject(t, root, false)
			assertCIPerformanceInstalled(t, root, rule)
			if changes := plannedChanges(t, root); len(changes) != 0 {
				t.Fatalf("second reconcile plans changes: %v", changes)
			}
		})
	}
}

func TestBuildProjectInitPromptIncludesCIPerformanceGuidance(t *testing.T) {
	prompt := buildProjectInitPrompt("/tmp/repo", "/tmp/repo/docs/CONSTITUTION.md")
	for _, want := range []string{
		".github/workflows/ci.yml",
		"docs/references/rules/ci-performance.md",
		"cancel-in-progress: true",
		"timeout-minutes",
		"fetch-depth: 1",
		"docs/references/testing.md",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("init prompt missing %q:\n%s", want, prompt)
		}
	}
}
