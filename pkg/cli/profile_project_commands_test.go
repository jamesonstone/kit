package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/applicationcard"
	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func TestProfilePlannerRejectsEscapingArtifactPaths(t *testing.T) {
	setupInitHome(t)
	cfg := config.Default()
	cfg.Agents = []string{"../AGENTS.md"}
	root := t.TempDir()
	_, err := buildInitRefreshPlan(context.Background(), root, initRefreshOptions{profile: true, seed: cfg})
	if err == nil || !strings.Contains(err.Error(), "must name a location inside Kit storage") {
		t.Fatalf("expected containment error, got %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("planning wrote to storage: %v, %v", entries, err)
	}
}

func TestProfileCommandsRouteGuidanceAndSourceChecksSeparately(t *testing.T) {
	for _, mode := range []projectprofile.Mode{projectprofile.CheckoutLocal, projectprofile.External} {
		t.Run(string(mode), func(t *testing.T) {
			profile := newCommandProfileFixture(t, mode)
			root := profile.SourceRoot
			profileRoot := profile.ArtifactRoot
			readme := filepath.Join(root, "README.md")
			ofr := "Source owner keeps this README.\n"
			writeFile(t, readme, ofr)
			workflow := filepath.Join(root, ".github", "workflows", "ci.yml")
			badWorkflow := "name: CI\non: [pull_request]\njobs:\n  build:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n"
			writeFile(t, workflow, badWorkflow)
			writeFile(t, filepath.Join(root, "main.go"), "package main\n\nfunc main() {}\n")
			cfg, err := config.Load(profileRoot)
			if err != nil {
				t.Fatal(err)
			}
			cfg.SourceFileLineLimit = 2
			if err := config.Save(profileRoot, cfg); err != nil {
				t.Fatal(err)
			}

			report, err := inspectCommandProject(root)
			if err != nil {
				t.Fatal(err)
			}
			if report.ProjectRoot != profileRoot || report.SourceRoot != root {
				t.Fatalf("inspect roots: got artifact %q and source %q", report.ProjectRoot, report.SourceRoot)
			}
			card, err := os.ReadFile(filepath.Join(profileRoot, "README.md"))
			if err != nil || applicationcard.Inspect(string(card)) != applicationcard.Present {
				t.Fatalf("profile has no application card: %v", err)
			}
			for _, path := range repositoryOnlyScaffoldPaths() {
				if _, err := os.Lstat(filepath.Join(profileRoot, path)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("profile populated repository-only scaffold %s: %v", path, err)
				}
			}

			project, err := findCommandProject(false)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			if err := checkProjectContractForRoots(&output, project.artifactRoot, project.sourceRoot, cfg, true); err == nil {
				t.Fatalf("expected failing source policy checks; got %s", output.String())
			}
			if !strings.Contains(output.String(), workflow) ||
				!strings.Contains(output.String(), filepath.Join(root, "main.go")) ||
				strings.Contains(output.String(), "missing Kit init scaffold artifact") {
				t.Fatalf("unexpected source and profile check output:\n%s", output.String())
			}

			resetReconcileFlags(t)
			rule := filepath.Join(profileRoot, filepath.FromSlash(rulesetTarget("profile-test")))
			if err := os.Remove(rule); err != nil {
				t.Fatal(err)
			}
			cmd := &cobra.Command{}
			cmd.SetOut(&output)
			output.Reset()
			reconcileDryRun, reconcileDiff = true, true
			if err := runReconcile(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "profile-test.md") || !strings.Contains(output.String(), "Kit profile storage: "+profileRoot) {
				t.Fatalf("missing profile drift preview: %s", output.String())
			}
			if _, err := os.Lstat(rule); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("profile dry run should not create the missing rule: %v", err)
			}

			reconcileDryRun, reconcileDiff = false, false
			if err := runReconcile(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(rule); err != nil {
				t.Fatalf("profile did not restore missing rule: %v", err)
			}
			for path, want := range map[string]string{readme: ofr, workflow: badWorkflow} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Errorf("profile changed source file %s: %v", path, err)
				}
			}
			if _, err := os.Lstat(filepath.Join(root, config.ConfigFileName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("profile wrote source config: %v", err)
			}
		})
	}
}

func newCommandProfileFixture(t *testing.T, mode projectprofile.Mode) *projectprofile.Profile {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a shell script for the gh identity response")
	}
	setupInitHome(t)
	stubRulesetRegistry(t, registryRulesetForTest("profile-test", []string{"coding-agent"}))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	bin := t.TempDir()
	gh := filepath.Join(bin, "gh")
	writeFile(t, gh, "#!/bin/sh\nprintf '%s\\n' '{\"id\":4321,\"full_name\":\"test-owner/profile-test\"}'\n")
	if err := os.Chmod(gh, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-b", "main"}, {"remote", "add", "origin", "https://github.com/test-owner/profile-test.git"}} {
		if out, err := runGit(root, args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	setWorkingDirectory(t, root)
	profile, err := projectprofile.Enroll(root, mode)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeProfileIssuePolicy(profile, config.IssueConfig{}, false); err != nil {
		t.Fatal(err)
	}
	if err := initializeProfileArtifacts(context.Background(), profile); err != nil {
		t.Fatal(err)
	}
	return profile
}

func TestProfileConfigSetUsesProjectIssuePolicy(t *testing.T) {
	profile := newCommandProfileFixture(t, projectprofile.External)
	path := filepath.Join(profile.ArtifactRoot, config.ConfigFileName)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	set := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		cmd := newConfigSetCommand()
		cmd.SetOut(&out)
		cmd.SetArgs(append(args, "--json"))
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	set("--issue-provider", "linear", "--linear-workspace", "test-owner",
		"--linear-team-id", "18ae1061-62af-4a96-86f8-b98f8fe4eb2e", "--linear-team-key", "ENG")
	preview := set("--issue-provider", "github", "--dry-run")
	if !strings.Contains(preview, `"dry_run":true`) || !strings.Contains(preview, `"target":`) {
		t.Fatalf("expected structured dry-run report: %s", preview)
	}
	cfg, err := loadOptInConfig(profile)
	if err != nil || cfg.Issues.EffectiveProvider() != "linear" || cfg.Issues.BranchPrefix() != "ENG-" {
		t.Fatalf("wrong effective profile policy: %#v, %v", cfg, err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("setting project issue policy unexpectedly changed the per-lane file: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(profile.SourceRoot, config.ConfigFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("setting project issue policy wrote to source: %v", err)
	}
}

func TestProfileInspectDoesNotFallBackToSourceConfiguration(t *testing.T) {
	profile := newCommandProfileFixture(t, projectprofile.CheckoutLocal)
	if err := config.Save(profile.SourceRoot, config.Default()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(profile.ArtifactRoot, config.ConfigFileName)); err != nil {
		t.Fatal(err)
	}
	report, err := inspectCommandProject(profile.SourceRoot)
	if err == nil || !strings.Contains(err.Error(), "profile guidance is missing") || report.ProjectRoot != profile.ArtifactRoot {
		t.Fatalf("missing profile must not read guidance from the source checkout: %+v, %v", report, err)
	}
}

func TestProfileHonorsTrackedSourceSkillsAndHealthPolicy(t *testing.T) {
	profile := newCommandProfileFixture(t, projectprofile.External)
	root := profile.SourceRoot
	disabled := false
	cfg := config.Default()
	cfg.Health = &config.HealthConfig{Managed: &disabled}
	cfg.AgentSkills = &config.AgentSkillsConfig{Enabled: true, LinkRoots: []string{".claude/skills"}}
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, ".agents", "skills", "reviewer", "README.md"), "Missing SKILL.md.\n")
	if out, err := runGit(root, "add", "--", config.ConfigFileName); err != nil {
		t.Fatalf("stage source policy fixture: %v\n%s", err, out)
	}

	project, err := findCommandProject(false)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := project.load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.IsHealthManaged() {
		t.Fatal("profile ignored the source health.managed=false policy")
	}
	var out bytes.Buffer
	err = checkProjectContractForRoots(&out, project.artifactRoot, project.sourceRoot, loaded, true)
	want := filepath.Join(root, ".agents", "skills", "reviewer", "SKILL.md")
	if err == nil || !strings.Contains(out.String(), want) {
		t.Fatalf("profile did not validate source skill bundle at %s: %v\n%s", want, err, out.String())
	}
	if _, err := os.Lstat(filepath.Join(root, ".claude")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("source skills validation created discovery paths: %v", err)
	}
}
