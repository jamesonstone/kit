package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/agentskills"
	"github.com/jamesonstone/kit/v3/internal/config"
)

const skillFixture = "---\nname: review-api\ndescription: Review an API change.\nclaude-extension: true\n---\nRead [the checklist](references/checklist.md).\n"

func TestAgentSkillsInitAndReconcileProduceEquivalentLinks(t *testing.T) {
	setupInitHome(t)
	const hostOne = ".claude/skills"
	const hostTwo = "tools/agent/skills"
	initRoot := t.TempDir()
	refreshRoot := t.TempDir()
	for _, root := range []string{initRoot, refreshRoot} {
		writeAgentSkillsFixture(t, root)
	}
	saveAgentSkillsConfig(t, refreshRoot, &config.AgentSkillsConfig{
		Enabled:   true,
		LinkRoots: []string{hostOne, hostTwo},
	})
	initArgs := []string{"--agent-skills", "--agent-skill-link-root=" + hostOne, "--agent-skill-link-root=" + hostTwo}

	t.Run("init preview", func(t *testing.T) {
		setWorkingDirectory(t, initRoot)
		cmd := agentSkillsInitCommand(t, initArgs)
		withInitFlags(t, func() {
			initPlanDryRun = true
			out := captureStdout(t, func() {
				if err := runInit(cmd, nil); err != nil {
					t.Fatal(err)
				}
			})
			assertAgentSkillsPreview(t, out)
		})
		assertFileDoesNotExist(t, filepath.Join(initRoot, config.ConfigFileName))
		assertNoAgentSkillsWrites(t, initRoot)
	})

	t.Run("reconcile diff", func(t *testing.T) {
		setWorkingDirectory(t, refreshRoot)
		before := readFile(t, filepath.Join(refreshRoot, config.ConfigFileName))
		resetReconcileFlags(t)
		reconcileDryRun, reconcileDiff = true, true
		out := runManagedReconcileForWorktreeTestKeepingFlags(t)
		assertAgentSkillsPreview(t, out)
		if !strings.Contains(out, "diff --git a/"+hostOne+"/review-api") || !strings.Contains(out, "new file mode 120000") {
			t.Fatalf("reconcile diff omitted the proposed link:\n%s", out)
		}
		assertNoAgentSkillsWrites(t, refreshRoot)
		if after := readFile(t, filepath.Join(refreshRoot, config.ConfigFileName)); before != after {
			t.Fatal("dry run changed the configuration")
		}
	})

	t.Run("init apply", func(t *testing.T) {
		setWorkingDirectory(t, initRoot)
		cmd := agentSkillsInitCommand(t, initArgs)
		withInitFlags(t, func() {
			initOutputOnly = true
			captureStdout(t, func() {
				if err := runInit(cmd, nil); err != nil {
					t.Fatal(err)
				}
			})
		})
	})

	t.Run("reconcile apply", func(t *testing.T) {
		setWorkingDirectory(t, refreshRoot)
		runManagedReconcileForWorktreeTest(t)
	})

	for _, root := range []string{initRoot, refreshRoot} {
		assertSkillLink(t, root, hostOne+"/review-api", "../../.agents/skills/review-api")
		assertSkillLink(t, root, hostTwo+"/review-api", "../../../.agents/skills/review-api")
		for _, host := range []string{hostOne, hostTwo} {
			entry := filepath.Join(root, host, "review-api")
			if got := readFile(t, filepath.Join(entry, "references/checklist.md")); got != "Check the route contract.\n" {
				t.Fatalf("linked reference = %q", got)
			}
			if got := readFile(t, filepath.Join(entry, "assets/example.txt")); got != "Example payload.\n" {
				t.Fatalf("linked asset = %q", got)
			}
		}
		if got := plannedChanges(t, root); len(got) != 0 {
			t.Fatalf("reconcile after apply planned additional changes: %v", got)
		}
	}
	if left, right := readFile(t, filepath.Join(initRoot, agentskills.GuidePath)), readFile(t, filepath.Join(refreshRoot, agentskills.GuidePath)); left != right {
		t.Fatalf("init and reconcile guides differ:\n%s\n%s", left, right)
	}
}

func TestAgentSkillsReconcilePreservesGuideAndExistingEntries(t *testing.T) {
	setupInitHome(t)
	root := t.TempDir()
	setWorkingDirectory(t, root)
	resetReconcileFlags(t)
	reconcileForce = true
	writeAgentSkillsFixture(t, root)
	const guide = "# Team skill notes\r\n\r\nKeep this wording.\r\n"
	writeFile(t, filepath.Join(root, agentskills.GuidePath), guide)
	const occupied = ".host/skills/review-api"
	const existing = ".other/skills/review-api"
	const added = ".next/skills/review-api"
	writeFile(t, filepath.Join(root, occupied, "team-owned.md"), "Keep this.\n")

	saveAgentSkillsConfig(t, root, &config.AgentSkillsConfig{Enabled: true, LinkRoots: []string{".host/skills", ".other/skills"}})
	out := runManagedReconcileForWorktreeTestKeepingFlags(t)
	if !strings.Contains(out, occupied) || !strings.Contains(out, "occupied") {
		t.Fatalf("missing collision diagnostic:\n%s", out)
	}
	assertSkillLink(t, root, existing, "../../.agents/skills/review-api")

	saveAgentSkillsConfig(t, root, &config.AgentSkillsConfig{Enabled: true, LinkRoots: []string{".next/skills"}})
	runManagedReconcileForWorktreeTestKeepingFlags(t)
	assertSkillLink(t, root, existing, "../../.agents/skills/review-api")
	assertSkillLink(t, root, added, "../../.agents/skills/review-api")

	// Removing the canonical bundle does not silently remove its old links.
	if err := os.Rename(filepath.Join(root, ".agents", "skills", "review-api"), filepath.Join(root, "retired-review-fixture")); err != nil {
		t.Fatal(err)
	}
	runManagedReconcileForWorktreeTestKeepingFlags(t)
	assertSkillLink(t, root, added, "../../.agents/skills/review-api")

	saveAgentSkillsConfig(t, root, &config.AgentSkillsConfig{Enabled: false, LinkRoots: []string{".disabled/skills"}})
	runManagedReconcileForWorktreeTestKeepingFlags(t)
	assertSkillLink(t, root, existing, "../../.agents/skills/review-api")
	assertSkillLink(t, root, added, "../../.agents/skills/review-api")
	assertFileDoesNotExist(t, filepath.Join(root, ".disabled"))
	if got := readFile(t, filepath.Join(root, agentskills.GuidePath)); got != guide {
		t.Fatalf("force changed the authoring guide: %q", got)
	}
	if got := readFile(t, filepath.Join(root, occupied, "team-owned.md")); got != "Keep this.\n" {
		t.Fatalf("force changed the existing destination: %q", got)
	}
}

func TestAgentSkillsReconcileRequiresRepositoryOptInAndExplicitRoots(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config string
		guide  bool
	}{
		{name: "omitted", config: "schema_version: 2\ninstruction_scaffold_version: 4\n"},
		{name: "disabled", config: "schema_version: 2\ninstruction_scaffold_version: 4\nagent_skills:\n  enabled: false\n  link_roots: [.claude/skills]\n"},
		{name: "legacy", config: "schema_version: 1\ninstruction_scaffold_version: 1\nskills_dir: .claude/skills\n"},
		{name: "enabled without roots", config: "schema_version: 2\ninstruction_scaffold_version: 4\nagent_skills:\n  enabled: true\n", guide: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := setupInitHome(t)
			writeFile(t, filepath.Join(home, ".config", "kit", config.ConfigFileName),
				"agent_skills:\n  enabled: true\n  link_roots: [.claude/skills]\n")
			root := t.TempDir()
			setWorkingDirectory(t, root)
			writeAgentSkillsFixture(t, root)
			writeFile(t, filepath.Join(root, config.ConfigFileName), tc.config)
			runManagedReconcileForWorktreeTest(t)
			assertFileDoesNotExist(t, filepath.Join(root, ".claude"))
			if tc.guide {
				if got := readFile(t, filepath.Join(root, agentskills.GuidePath)); !strings.Contains(got, "SKILL.md") {
					t.Fatalf("authoring guide lacks skill instructions: %s", got)
				}
			} else {
				assertFileDoesNotExist(t, filepath.Join(root, agentskills.GuidePath))
			}
		})
	}
}

func TestAgentSkillsProjectCheckDistinguishesFormatErrorsAndAdvisories(t *testing.T) {
	setupInitHome(t)
	projectRoot := setupCoherentProjectForCheck(t)
	setWorkingDirectory(t, projectRoot)
	cfg := loadMigratedConfig(t, projectRoot)
	cfg.AgentSkills = &config.AgentSkillsConfig{Enabled: true}
	if err := config.Save(projectRoot, cfg); err != nil {
		t.Fatal(err)
	}
	previousProject, previousAll := checkProject, checkAll
	checkProject, checkAll = true, false
	t.Cleanup(func() { checkProject, checkAll = previousProject, previousAll })

	run := func() (string, error) {
		var err error
		out := captureStdout(t, func() { err = runCheck(checkCmd, nil) })
		return out, err
	}
	if out, err := run(); err != nil {
		t.Fatalf("absent root failed project check: %v\n%s", err, out)
	}
	writeAgentSkillsFixture(t, projectRoot)
	out, err := run()
	if err != nil || !strings.Contains(out, "claude-extension") || !strings.Contains(out, ".agents/skills/review-api/SKILL.md") {
		t.Fatalf("project check advisory = %v\n%s", err, out)
	}

	for _, name := range []string{"z-broken", "a-broken"} {
		writeFile(t, filepath.Join(projectRoot, ".agents", "skills", name, "SKILL.md"),
			"---\nname: "+name+"\ndescription: 7\n---\nInstructions.\n")
	}
	out, err = run()
	if err == nil || !strings.Contains(err.Error(), "2 blocking") {
		t.Fatalf("project check format error = %v\n%s", err, out)
	}
	left := strings.Index(out, ".agents/skills/a-broken/SKILL.md")
	right := strings.Index(out, ".agents/skills/z-broken/SKILL.md")
	if left < 0 || right <= left {
		t.Fatalf("unstable or missing path diagnostics:\n%s", out)
	}
	if repeated, _ := run(); repeated != out {
		t.Fatalf("repeated project check output changed:\n%s", repeated)
	}
	cfg.AgentSkills.Enabled = false
	if err := config.Save(projectRoot, cfg); err != nil {
		t.Fatal(err)
	}
	if out, err := run(); err != nil || strings.Contains(out, "SKILL.md") {
		t.Fatalf("disabled feature affected project check: %v\n%s", err, out)
	}
}

func TestAgentSkillsPrimaryReconcileWritesOnlyInLinkedWorktree(t *testing.T) {
	setupMigrationEnvironment(t)
	root := freshInitProject(t)
	writeAgentSkillsFixture(t, root)
	writeFile(t, filepath.Join(root, agentskills.GuidePath), "Existing guide.\n")
	ignore := filepath.Join(root, gitignorePath)
	writeFile(t, ignore, readFile(t, ignore)+"\n.host/\n")
	cfg := loadMigratedConfig(t, root)
	cfg.AgentSkills = &config.AgentSkillsConfig{Enabled: true, LinkRoots: []string{".host/skills"}}
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	commitMigrationFixture(t, root)
	worktrees := t.TempDir()
	stubReconcileWorktreeRoot(t, worktrees)

	out := runManagedReconcileForWorktreeTest(t)
	lane := filepath.Join(worktrees, filepath.Base(root), reconcileBranch)
	if !strings.Contains(out, lane) {
		t.Fatalf("output did not announce the linked worktree:\n%s", out)
	}
	assertSkillLink(t, lane, ".host/skills/review-api", "../../.agents/skills/review-api")
	if got := reconcileGitOutput(t, root, "status", "--porcelain"); got != "" {
		t.Fatalf("reconcile modified the primary checkout:\n%s", got)
	}
}

func saveAgentSkillsConfig(t *testing.T, root string, skills *config.AgentSkillsConfig) {
	t.Helper()
	cfg := config.Default()
	cfg.AgentSkills = skills
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}
}

func writeAgentSkillsFixture(t *testing.T, root string) {
	t.Helper()
	bundle := filepath.Join(root, ".agents", "skills", "review-api")
	writeFile(t, filepath.Join(bundle, "SKILL.md"), skillFixture)
	writeFile(t, filepath.Join(bundle, "references/checklist.md"), "Check the route contract.\n")
	writeFile(t, filepath.Join(bundle, "assets/example.txt"), "Example payload.\n")
}

func assertAgentSkillsPreview(t *testing.T, out string) {
	t.Helper()
	for _, want := range []string{
		agentskills.GuidePath, ".claude/skills/review-api", "tools/agent/skills/review-api",
		"../../.agents/skills/review-api", "../../../.agents/skills/review-api",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("preview omitted %q:\n%s", want, out)
		}
	}
}

func assertNoAgentSkillsWrites(t *testing.T, root string) {
	t.Helper()
	for _, name := range []string{agentskills.GuidePath, ".claude", "tools"} {
		assertFileDoesNotExist(t, filepath.Join(root, name))
	}
}

func assertSkillLink(t *testing.T, root, name, target string) {
	t.Helper()
	actual, err := os.Readlink(filepath.Join(root, name))
	if err != nil || filepath.ToSlash(actual) != target {
		t.Fatalf("read link %s = %q, %v; want %q", name, actual, err, target)
	}
}
