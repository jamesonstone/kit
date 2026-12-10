package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3"
	"github.com/jamesonstone/kit/v3/internal/applicationcard"
)

const cardUpkeepRule = "In every application repository, keep one Markdown application card"

func TestRunInitAndReconcileApplicationCard(t *testing.T) {
	for _, existing := range []bool{false, true} {
		name := "empty"
		if existing {
			name = "custom README and agent guidance"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			setupInitHome(t)
			setWorkingDirectory(t, root)
			nameOnDisk := readmePath
			if existing {
				nameOnDisk = "readme.md"
			}
			readme := filepath.Join(root, nameOnDisk)
			workflow := filepath.Join(root, applicationCardWorkflowPath)
			agent := filepath.Join(root, "AGENTS.md")
			original := "# Example\n\nProcesses example jobs.\n\n[![Custom badge](image.svg)](status.md)\n\n## Commands\n\nUse the test fixture.\n\n## Maintainers\n\nContact the example team.\n"
			customGuidance := "## Project guidance\n\nUse fixture data for tests.\n"
			if existing {
				writeFile(t, readme, original)
				writeFile(t, agent, "# AGENTS\n\n"+customGuidance)
			}
			withInitFlags(t, func() {
				initAllowOverwrite = existing
				_ = captureStdout(t, func() {
					if err := runInit(initCmd, nil); err != nil {
						t.Fatalf("kit init: %v", err)
					}
				})
			})
			assertApplicationCardScaffold(t, root)
			if existing {
				if name, err := readmePathIn(root); err != nil || name != nameOnDisk {
					t.Fatalf("kit init changed README filename: %q, %v", name, err)
				}
				if got := readFile(t, readme); got != applicationcard.Insert(original) {
					t.Fatalf("kit init changed existing README content:\n%s", got)
				}
				if got := readFile(t, agent); !strings.Contains(got, customGuidance) {
					t.Fatalf("kit init lost project-owned instructions:\n%s", got)
				}
			}

			writeFile(t, readme, original)
			if err := os.Remove(workflow); err != nil {
				t.Fatal(err)
			}
			writeFile(t, agent, strings.Replace(readFile(t, agent), cardUpkeepRule, "Keep previous agent guidance", 1))
			runManagedReconcileForWorktreeTest(t)
			assertApplicationCardScaffold(t, root)
			if got := readFile(t, readme); got != applicationcard.Insert(original) {
				t.Fatalf("kit reconcile changed existing README content:\n%s", got)
			}
			if existing && !strings.Contains(readFile(t, agent), customGuidance) {
				t.Fatal("kit reconcile lost project-owned instructions")
			}

			authored := strings.Replace(readFile(t, readme), "Unknown. Review repository evidence.", "Processes example jobs.", 1)
			writeFile(t, readme, authored)
			before := readFile(t, agent)
			runManagedReconcileForWorktreeTest(t)
			assertApplicationCardScaffold(t, root)
			if readFile(t, readme) != authored || readFile(t, agent) != before {
				t.Fatal("second reconcile modified the authored card or agent guidance")
			}
		})
	}
}

func assertApplicationCardScaffold(t *testing.T, root string) {
	t.Helper()
	name, err := readmePathIn(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(root, name)); applicationcard.Inspect(got) != applicationcard.Present {
		t.Fatalf("expected one application card:\n%s", got)
	}
	if got := readFile(t, filepath.Join(root, applicationCardWorkflowPath)); got != kit.ApplicationCardWorkflow {
		t.Fatal("expected canonical workflow")
	}
	for _, name := range []string{"AGENTS.md", "CLAUDE.md", ".github/copilot-instructions.md"} {
		instructions := readFile(t, filepath.Join(root, name))
		if strings.Count(instructions, cardUpkeepRule) != 1 || !strings.Contains(instructions, "Update affected cells in the same PR") {
			t.Fatalf("expected exactly one upkeep rule in %s", name)
		}
	}
}
