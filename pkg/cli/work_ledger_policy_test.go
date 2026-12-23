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

func TestAgentInstructionsOmitWorkLedger(t *testing.T) {
	registry, err := embeddedRulesetRegistry(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	documents := map[string]string{"contract": templates.UniversalContractBlock()}
	for _, rule := range registry {
		if rule.Slug == "delivery" || rule.Slug == "work-cleanup" {
			documents[rule.Slug] = rule.Content
		}
	}
	if len(documents) != 3 {
		t.Fatal("delivery and work-cleanup rules must be embedded")
	}
	for name, content := range documents {
		for _, retired := range []string{"work_ledger", "work ledger", "Plane MCP"} {
			if strings.Contains(strings.ToLower(content), strings.ToLower(retired)) {
				t.Errorf("%s contains retired Work Ledger guidance %q", name, retired)
			}
		}
	}
}

func TestInstructionPlanRemovesLedgerNoteWithProviderConfigured(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".kit.yaml"), "work_ledger:\n  provider: plane\n  plane:\n    workspace: example\n    project: WL\n")

	guidance := "\n## Project guidance\n\nKeep this text.\n"
	note := "\n<!-- BEGIN KIT-MANAGED WORK LEDGER -->\nProvider `plane`. Workspace `example`. Project `WL`. States: active `Active`, in review `In review`, done `Done`. Owner label: `unset`. The repository owner supplies this target. Follow `delivery` for the lifecycle. Kit stores no credentials and does not call the ledger API.\n<!-- END KIT-MANAGED WORK LEDGER -->\n"
	for _, path := range []string{agentsMDPath, claudeMDPath, copilotInstructionsPath} {
		entry := templates.InstructionEntryFile(path)
		file := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, file, entry+note+"\n"+guidance)
		cfg := &config.Config{}
		plan, err := planInstructionArtifactWrite(root, path, instructionFileWriteModeConverge, false, cfg)
		if err != nil || plan.result != instructionFileUpdated || plan.content != entry+guidance {
			t.Fatalf("%s: expected retired note removal, got result %s and error %v", path, plan.result, err)
		}
		writeFile(t, file, plan.content)
		plan, err = planInstructionArtifactWrite(root, path, instructionFileWriteModeConverge, false, cfg)
		if err != nil || plan.result != instructionFileSkipped {
			t.Fatalf("%s: second pass = %+v, %v", path, plan, err)
		}
	}
}

func TestPublishedWorkLedgerExampleUsesTheConfigSchema(t *testing.T) {
	for _, name := range []string{"docs/configuration.md"} {
		content := readRepositoryFile(t, name)
		_, sample, found := strings.Cut(content, "```yaml\nwork_ledger:\n")
		if !found {
			t.Fatalf("%s has no work ledger YAML example", name)
		}
		sample, _, found = strings.Cut(sample, "```")
		if !found {
			t.Fatalf("%s has an unclosed YAML example", name)
		}
		example := strings.NewReplacer("<workspace>", "example-workspace", "<project>", "WL", "<owner-label>", "agent:example").Replace(sample)
		cfg, inspection, err := config.ParseWithInspection([]byte("schema_version: 2\nwork_ledger:\n" + example))
		if err != nil || inspection.HasErrors() || !cfg.WorkLedger.Enabled() || cfg.WorkLedger.Plane.Project != "WL" {
			t.Fatalf("%s example: cfg=%#v inspection=%+v err=%v", name, cfg, inspection, err)
		}
	}
}
