//go:build darwin || linux || dragonfly || freebsd || netbsd || openbsd

package worktreeprep

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSourceApprovalWaitsForPreviouslyPublishedRecordToSettle(t *testing.T) {
	root := resolvedPath(t.TempDir())
	t.Setenv("XDG_DATA_HOME", root)
	dir, err := direnvAllowDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := makeTrustedDir(dir); err != nil {
		t.Fatal(err)
	}
	record := direnvSourceApproval{configDir: root, targetKey: "test-approval", targetStatus: direnvAllowed}
	path := filepath.Join(root, ".envrc")
	marker := filepath.Join(dir, record.targetKey)
	firstValidating := make(chan struct{})
	finishFirst := make(chan struct{})
	defer close(finishFirst)
	firstDone := make(chan error, 1)
	go func() {
		firstDone <- publishValidatedSourceApproval(t.Context(), record, path, func() (direnvSourceApproval, error) {
			close(firstValidating)
			<-finishFirst
			return direnvSourceApproval{}, errors.New("final check rejected")
		})
	}()
	select {
	case <-firstValidating:
	case err := <-firstDone:
		t.Fatalf("unexpected first completion: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("first run never reached final validation")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	err = publishValidatedSourceApproval(ctx, record, path, func() (direnvSourceApproval, error) {
		t.Error("second run reached validation while the first had not finished")
		return record, nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("concurrent approval returned %v, want context deadline", err)
	}
	finishFirst <- struct{}{}
	if err := <-firstDone; err == nil {
		t.Fatal("first run should reject")
	}
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		t.Fatalf("first run left a provisional approval: %v", err)
	}
	if err := publishValidatedSourceApproval(t.Context(), record, path, func() (direnvSourceApproval, error) { return record, nil }); err != nil {
		t.Fatalf("retry should approve after first run settles: %v", err)
	}
}
