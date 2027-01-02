package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func TestProfileReconcilePlansMissingConfigurationBeforeWriting(t *testing.T) {
	profile := newCommandProfileFixture(t, projectprofile.External)
	resetReconcileFlags(t)
	profileConfig := filepath.Join(profile.ArtifactRoot, config.ConfigFileName)
	rule := filepath.Join(profile.ArtifactRoot, filepath.FromSlash(rulesetTarget("profile-test")))
	lock := filepath.Join(profile.ArtifactRoot, ".kit-profile-artifacts.lock")
	for _, path := range []string{profileConfig, rule, lock} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	assertAbsent := func() {
		t.Helper()
		for _, path := range []string{profileConfig, rule, lock} {
			if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("reconcile wrote before printing its plan: %s, %v", path, err)
			}
		}
	}
	cmd := &cobra.Command{}
	var output bytes.Buffer
	cmd.SetOut(&output)
	reconcileRefreshFiles = []string{makefilePath}
	if err := runReconcile(cmd, nil); err == nil || !strings.Contains(err.Error(), makefilePath) {
		t.Fatalf("expected repository-only file to be rejected, got %v", err)
	}
	assertAbsent()

	reconcileRefreshFiles = []string{readmePath}
	reconcileDryRun = true
	if err := runReconcile(cmd, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "create .kit.yaml") || !strings.Contains(output.String(), "create "+rulesetTarget("profile-test")) {
		t.Fatalf("preview omitted bootstrap changes:\n%s", output.String())
	}
	assertAbsent()

	reconcileDryRun = false
	cmd.SetOut(profilePlanFailWriter{})
	if err := runReconcile(cmd, nil); err == nil {
		t.Fatal("expected a prewrite output error")
	}
	assertAbsent()

	output.Reset()
	cmd.SetOut(&output)
	if err := runReconcile(cmd, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "create .kit.yaml") || !strings.Contains(output.String(), "create "+rulesetTarget("profile-test")) {
		t.Fatalf("write plan omitted bootstrap changes:\n%s", output.String())
	}
	for _, path := range []string{profileConfig, rule} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("bootstrap did not write %s: %v", path, err)
		}
	}
}

type profilePlanFailWriter struct{}

func (profilePlanFailWriter) Write([]byte) (int, error) {
	return 0, errors.New("cannot print reconcile plan")
}
