package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"testing"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func TestProfileIssuePolicySharedAcrossWorkingLanes(t *testing.T) {
	first := newCommandProfileFixture(t, projectprofile.CheckoutLocal)
	second := *first
	second.LaneID = "second"
	if err := os.Remove(profileIssuePolicyPath(first)); err != nil {
		t.Fatal(err)
	}

	if _, err := loadProfileIssuePolicy(first); err == nil {
		t.Fatal("missing issue policy silently selected GitHub")
	}
	initial := config.IssueConfig{}
	if err := initializeProfileIssuePolicy(first, initial, false); err != nil {
		t.Fatal(err)
	}
	initial, err := loadProfileIssuePolicy(first)
	if err != nil {
		t.Fatal(err)
	}

	want := config.IssueConfig{Provider: "linear", Linear: config.LinearConfig{
		Workspace: "example", TeamID: "a9092f84-fd53-4586-8634-a883561984be", TeamKey: "ENG",
	}}
	if err := saveProfileIssuePolicy(context.Background(), first, initial, want); err != nil {
		t.Fatal(err)
	}
	if err := initializeProfileIssuePolicy(&second, config.IssueConfig{}, false); err != nil {
		t.Fatal(err)
	}
	got, err := loadProfileIssuePolicy(&second)
	if err != nil || !sameProfileIssuePolicy(got, want) {
		t.Fatalf("fresh lane policy = %#v, %v", got, err)
	}
	if err := saveProfileIssuePolicy(context.Background(), first, initial, initial); err == nil {
		t.Fatal("stale issue settings were accepted")
	}
}

func TestProfileRespectsRepositoryIssuePolicy(t *testing.T) {
	p := &projectprofile.Profile{SourceRoot: t.TempDir(), ProjectDir: t.TempDir()}
	source := filepath.Join(p.SourceRoot, config.ConfigFileName)
	if err := os.WriteFile(source, []byte("schema_version: 2\nissues:\n  provider: linear\n  linear:\n    workspace: example\n    team_id: a9092f84-fd53-4586-8634-a883561984be\n    team_key: ENG\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := initializeProfileIssuePolicy(p, config.IssueConfig{}, false); err != nil {
		t.Fatal(err)
	}
	got, err := loadProfileIssuePolicy(p)
	if err != nil || got.BranchPrefix() != "ENG-" {
		t.Fatalf("source issue policy = %#v, %v", got, err)
	}
	if path := effectiveProfileIssuePolicyPath(p); path != source {
		t.Fatalf("policy path = %s, want %s", path, source)
	}
	for _, dry := range []bool{false, true} {
		cmd := newConfigSetCommand()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetContext(context.Background())
		if err := cmd.ParseFlags([]string{"--issue-provider=github"}); err != nil {
			t.Fatal(err)
		}
		if dry {
			if err := cmd.ParseFlags([]string{"--dry-run"}); err != nil {
				t.Fatal(err)
			}
		}
		if err := runProfileConfigSet(cmd, p); err == nil || !strings.Contains(err.Error(), "source repository .kit.yaml") {
			t.Fatalf("dry=%v: source ownership error = %v", dry, err)
		}
		if err := cmd.ParseFlags([]string{"--issue-provider=linear"}); err != nil {
			t.Fatal(err)
		}
		if err := runProfileConfigSet(cmd, p); err != nil {
			t.Fatalf("dry=%v: unchanged source-owned settings: %v", dry, err)
		}
	}
}

func TestProfileConcurrentIssuePolicySavesRejectStaleWriter(t *testing.T) {
	first := newCommandProfileFixture(t, projectprofile.CheckoutLocal)
	second := *first
	second.ArtifactRoot = t.TempDir()
	ctx := context.Background()
	before := config.IssueConfig{}
	start := make(chan struct{})
	got := make(chan error, 2)
	for i, p := range []*projectprofile.Profile{first, &second} {
		want := config.IssueConfig{Provider: "linear", Linear: config.LinearConfig{
			Workspace: "example", TeamID: "a9092f84-fd53-4586-8634-a883561984be", TeamKey: []string{"FIRST", "SECOND"}[i],
		}}
		go func() {
			<-start
			got <- saveProfileIssuePolicy(ctx, p, before, want)
		}()
	}
	close(start)
	var successes, stale int
	for range 2 {
		if err := <-got; err == nil {
			successes++
		} else if strings.Contains(err.Error(), "changed during planning") {
			stale++
		} else {
			t.Fatal(err)
		}
	}
	if successes != 1 || stale != 1 {
		t.Fatalf("expected one policy update and one stale writer, got %d and %d", successes, stale)
	}
}

func TestProfileConfigCheckReportsInvalidSourceOverrides(t *testing.T) {
	p := newCommandProfileFixture(t, projectprofile.External)
	writeFile(t, filepath.Join(p.SourceRoot, config.ConfigFileName), `schema_version: 2
aws:
  profile: dev
  account_id: "bad"
  region: us-east-1
shell:
  command: [" "]
`)
	previous := configCheckJSON
	t.Cleanup(func() { configCheckJSON = previous })
	configCheckJSON = true
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	if err := runConfigCheck(cmd, nil); err == nil {
		t.Fatal("config check accepted invalid overrides")
	}
	var report configCheckReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("missing validation report: %v, %s", err, out.String())
	}
	if report.Valid || !report.AWS.Configured || report.AWS.AccountID != "bad" {
		t.Fatalf("invalid effective AWS context reported incorrectly: %+v", report)
	}
	for _, field := range []string{"aws.account_id", "shell.command"} {
		var found bool
		for _, f := range report.Findings {
			found = found || (f.Field == field && f.Severity == config.FindingError && !f.Repairable)
		}
		if !found {
			t.Errorf("missing source-owned validation error for %s: %+v", field, report.Findings)
		}
	}
	if _, err := loadOptInConfig(p); err == nil || !strings.Contains(err.Error(), "shell.command") {
		t.Fatalf("profile load did not reject invalid shell override: %v", err)
	}
}

func TestProfileEnrollmentDetectsDefaultBranchCardAutomation(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := runGit(root, args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	if err := rejectSourceCardAutomation(root); err != nil {
		t.Fatalf("an empty checkout without origin/HEAD should be eligible: %v", err)
	}

	path := ".github/workflows/custom-card.yml"
	writeFile(t, filepath.Join(root, path), "# Kit-managed application card workflow.\n")
	run("add", "--", path)
	run("-c", "user.name=Test User", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "Add card workflow")
	run("update-ref", "refs/remotes/origin/main", "HEAD")
	run("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	run("switch", "-c", "topic")
	run("rm", "--", path)
	if err := rejectSourceCardAutomation(root); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("expected default-branch automation at %s, got %v", path, err)
	}
}

func TestProfileConfigRemediationPreservesSourceAWSOwnership(t *testing.T) {
	profile := newCommandProfileFixture(t, projectprofile.External)
	writeFile(t, filepath.Join(profile.SourceRoot, config.ConfigFileName),
		"schema_version: 2\naws:\n  profile: source\n  account_id: '123456789012'\n  region: us-east-1\n")
	writeFile(t, filepath.Join(profile.ArtifactRoot, config.ConfigFileName), "schema_version: 1\n")
	cfg, inspection, err := config.LoadWithInspection(profile.ArtifactRoot)
	if err != nil {
		t.Fatal(err)
	}
	stubAWSContext(t, "local\n", "")
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	cmd.SetIn(strings.NewReader("\n"))
	project := commandProject{artifactRoot: profile.ArtifactRoot, sourceRoot: profile.SourceRoot, profile: profile}
	changed, err := remediateCommandProjectConfig(cmd, project, cfg, inspection)
	if err != nil || !changed {
		t.Fatalf("artifact schema remediation = %v, %v", changed, err)
	}
	if strings.Contains(out.String(), "AWS") || !strings.Contains(out.String(), "Updated .kit.yaml") {
		t.Fatalf("expected schema repair alone, got %s", out.String())
	}
	cfg, _, err = config.LoadWithInspection(profile.ArtifactRoot)
	if err != nil || cfg.AWS != nil || cfg.SchemaVersion != config.CurrentSchemaVersion {
		t.Fatalf("artifact config after schema repair = %+v, %v", cfg, err)
	}
}
