package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/spf13/cobra"
)

func TestRunInitPersistsExplicitAgentSkillsConfig(t *testing.T) {
	cases := []struct {
		name  string
		flags []string
		want  []string
	}{
		{name: "omitted"},
		{name: "no link roots", flags: []string{"--agent-skills"}},
		{
			name:  "repeatable roots",
			flags: []string{"--agent-skills", "--agent-skill-link-root=.first/skills", "--agent-skill-link-root=.second/skills"},
			want:  []string{".first/skills", ".second/skills"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			setupInitHome(t)
			setWorkingDirectory(t, root)
			cmd := agentSkillsInitCommand(t, tc.flags)
			withInitFlags(t, func() {
				initOutputOnly = true
				_ = captureStdout(t, func() {
					if err := runInit(cmd, nil); err != nil {
						t.Fatal(err)
					}
				})
			})

			cfg, _, err := config.ParseForRepositoryWrite([]byte(readFile(t, filepath.Join(root, config.ConfigFileName))))
			if err != nil {
				t.Fatal(err)
			}
			if len(tc.flags) == 0 {
				if cfg.AgentSkills != nil {
					t.Fatalf("unspecified agent skills written to config: %#v", cfg.AgentSkills)
				}
			} else if !cfg.AgentSkills.IsEnabled() || !slices.Equal(cfg.AgentSkills.LinkRoots, tc.want) {
				t.Fatalf("agent skills config = %#v, want enabled and roots %v", cfg.AgentSkills, tc.want)
			}
			global, err := config.GlobalConfigPath()
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(readFile(t, global), "agent_skills:") {
				t.Fatalf("project opt-in was written to global configuration")
			}
		})
	}
}

func TestRunInitRejectsInvalidAgentSkillFlags(t *testing.T) {
	cases := []struct {
		name  string
		flags []string
		want  string
	}{
		{
			name: "without opt-in", flags: []string{"--agent-skills=false", "--agent-skill-link-root=.host/skills"},
			want: "--agent-skill-link-root requires --agent-skills",
		},
		{
			name: "empty link root", flags: []string{"--agent-skills", "--agent-skill-link-root="},
			want: "--agent-skill-link-root must not be empty",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			setupInitHome(t)
			setWorkingDirectory(t, root)
			cmd := agentSkillsInitCommand(t, tc.flags)
			withInitFlags(t, func() {
				initOutputOnly = true
				err := runInit(cmd, nil)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("runInit() error = %v, want %q", err, tc.want)
				}
			})
			if config.Exists(root) {
				t.Fatal("init wrote project config after rejecting flags")
			}
		})
	}
}

func TestAgentSkillsConfigSurvivesForcedReset(t *testing.T) {
	root := t.TempDir()
	setupInitHome(t)
	writeFile(t, filepath.Join(root, config.ConfigFileName), `schema_version: 2
specs_dir: previous-specs
agent_skills:
  enabled: true
  link_roots: [.host/skills]
`)
	opts := initRefreshOptions{force: true}
	targets := map[string]bool{config.ConfigFileName: true}
	cfg, change, err := initRefreshConfig(root, opts, targets)
	if err != nil {
		t.Fatal(err)
	}
	written, _, err := config.ParseForRepositoryWrite([]byte(change.after))
	if err != nil {
		t.Fatal(err)
	}
	for _, settings := range []*config.AgentSkillsConfig{cfg.AgentSkills, written.AgentSkills} {
		if !settings.IsEnabled() || !slices.Equal(settings.LinkRoots, []string{".host/skills"}) {
			t.Fatalf("forced reset lost project opt-in: %#v", settings)
		}
	}
	if written.SpecsDir == "previous-specs" {
		t.Fatal("fixture did not reset other project settings")
	}
}

func agentSkillsInitCommand(t *testing.T, args []string) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{}
	bindIssueProviderFlags(cmd)
	bindAgentSkillsInitFlags(cmd)
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestAgentSkillsPreservesCustomGitMetadata(t *testing.T) {
	root := t.TempDir()
	if out, err := runGit(root, "init", "--separate-git-dir", filepath.Join(root, ".metadata")); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	writeFile(t, filepath.Join(root, ".agents/skills/README.md"), "Existing guide.\n")
	if findings := auditAgentSkills(root); len(findings) != 0 {
		t.Fatalf("empty skills directory produced findings: %+v", findings)
	}
	writeFile(t, filepath.Join(root, ".agents/skills/review-api/SKILL.md"),
		"---\nname: review-api\ndescription: Review an API.\n---\nReview the documented API contract.\n")
	cfg := config.Default()
	cfg.AgentSkills = &config.AgentSkillsConfig{Enabled: true, LinkRoots: []string{".metadata/skills", ".host/skills"}}
	changes, notes := appendAgentSkillsPlan(root, cfg, nil, nil)
	if len(notes) != 1 || !strings.Contains(notes[0], ".metadata/skills: discovery root overlaps Git metadata") {
		t.Fatalf("unexpected diagnostics: %v", notes)
	}
	if len(changes) != 1 || changes[0].relativePath != ".host/skills/review-api" {
		t.Fatalf("unexpected planned changes: %+v", changes)
	}
}

func TestAgentSkillsInitPreservesSpecsAndMintPaths(t *testing.T) {
	setupInitHome(t)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".agents/skills/specs/SKILL.md"),
		"---\nname: specs\ndescription: Review a spec.\n---\nReview the spec.\n")
	cfg := config.Default()
	cfg.AgentSkills = &config.AgentSkillsConfig{
		Enabled: true,
		LinkRoots: []string{
			"docs", ".github/workflows/mint-release.yaml/skills", ".host/skills",
		},
	}
	withInitFlags(t, func() {
		release, err := lookupMintActionRelease()
		if err != nil {
			t.Fatal(err)
		}
		plan, err := planInitProject(root, cfg, release)
		if err != nil {
			t.Fatal(err)
		}
		var links []string
		for _, change := range plan.changes {
			if change.skill != nil && change.skill.Target != "" {
				links = append(links, change.relativePath)
			}
		}
		if !slices.Equal(links, []string{".host/skills/specs"}) {
			t.Fatalf("unexpected skill links: %v", links)
		}
		notes := strings.Join(plan.notes, "\n")
		for _, want := range []string{"docs/specs: overlaps project specs", "mint-release.yaml/skills/specs: overlaps planned change"} {
			if !strings.Contains(notes, want) {
				t.Errorf("missing diagnostic %q in %s", want, notes)
			}
		}
	})
}

func TestAgentSkillsApplyFailurePreservesCompletedCreations(t *testing.T) {
	root := t.TempDir()
	writeAgentSkillsFixture(t, root)
	cfg := config.Default()
	cfg.AgentSkills = &config.AgentSkillsConfig{Enabled: true, LinkRoots: []string{".first/skills", ".second/skills"}}
	regular := newInitRefreshFileChange(root, "normal.md", "", "Normal scaffold.\n", instructionFileCreated)
	changes, _ := appendAgentSkillsPlan(root, cfg, []initRefreshFileChange{*regular}, nil)
	destination := filepath.Join(root, ".second/skills/review-api")
	writeFile(t, destination, "Claimed after planning.\n")
	if err := applyInitRefreshFileChangesAtomically(changes); err == nil || !strings.Contains(err.Error(), "completed project writes were kept") {
		t.Fatalf("unexpected apply error: %v", err)
	}
	assertSkillLink(t, root, ".first/skills/review-api", "../../.agents/skills/review-api")
	if readFile(t, destination) != "Claimed after planning.\n" ||
		readFile(t, filepath.Join(root, "normal.md")) != "Normal scaffold.\n" {
		t.Fatal("apply changed a pre-existing entry or rolled back a completed addition")
	}
	retry, _ := appendAgentSkillsPlan(root, cfg, nil, nil)
	if len(retry) != 0 {
		t.Fatalf("retry planned changes to occupied paths: %+v", retry)
	}
}
