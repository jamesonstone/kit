package cli

import (
	"os"
	"path/filepath"
	"strings"

	"testing"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
)

func TestProfileIssuePolicySharedAcrossWorkingLanes(t *testing.T) {
	project := t.TempDir()
	source := t.TempDir()
	first := &projectprofile.Profile{SourceRoot: source, ProjectDir: project, LaneID: "first"}
	second := &projectprofile.Profile{SourceRoot: source, ProjectDir: project, LaneID: "second"}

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
	if err := saveProfileIssuePolicy(first, initial, want); err != nil {
		t.Fatal(err)
	}
	if err := initializeProfileIssuePolicy(second, config.IssueConfig{}, false); err != nil {
		t.Fatal(err)
	}
	got, err := loadProfileIssuePolicy(second)
	if err != nil || !sameProfileIssuePolicy(got, want) {
		t.Fatalf("fresh lane policy = %#v, %v", got, err)
	}
	if err := saveProfileIssuePolicy(first, initial, initial); err == nil {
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
	if err := saveProfileIssuePolicy(p, got, config.IssueConfig{}); err == nil {
		t.Fatal("profile overrode source issue policy")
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
