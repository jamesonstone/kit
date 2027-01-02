//go:build unix || windows

package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProfileRejectsHardLinkedArtifact(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.WriteFile(source, []byte("source\n"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyProfileFileLinks(source, info); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(root, "artifact")
	if err := os.Link(source, linked); err != nil {
		t.Skipf("fixture filesystem does not support hard links: %v", err)
	}
	info, err = os.Stat(linked)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyProfileFileLinks(linked, info); err == nil {
		t.Fatal("profile accepted an artifact hard-linked to source")
	}
}
