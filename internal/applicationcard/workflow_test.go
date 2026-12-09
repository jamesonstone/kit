package applicationcard

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/jamesonstone/kit/v3"
	"gopkg.in/yaml.v3"
)

func TestApplicationCardWorkflow(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node is required to run the GitHub Script fixture")
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				With struct {
					Script string
				}
			}
		}
	}
	if err := yaml.Unmarshal([]byte(kit.ApplicationCardWorkflow), &workflow); err != nil {
		t.Fatal(err)
	}
	var scripts []string
	for _, step := range workflow.Jobs["propose"].Steps {
		if step.With.Script != "" {
			scripts = append(scripts, step.With.Script)
		}
	}
	if len(scripts) != 2 {
		t.Fatalf("expected snapshot and publication scripts, got %d", len(scripts))
	}
	original := "# Widget\r\n\r\nExample widget.\r\n\r\n## Commands\r\n\r\nRun the fixture.\r\n"
	input, err := json.Marshal(append(scripts, original, Insert(original)))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUNNER_TEMP", t.TempDir())
	cmd := exec.CommandContext(t.Context(), node, "testdata/workflow.cjs")
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("workflow fixture: %v\n%s", err, output)
	}
	t.Logf("%s", output)
}
