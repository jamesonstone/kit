//go:build windows || darwin || linux || dragonfly || freebsd || netbsd || openbsd

package projectprofile

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestArtifactLockSerializesIndependentHandles(t *testing.T) {
	profile := testArtifactLockProfile(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	release, err := profile.LockArtifacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	wait, stop := context.WithTimeout(ctx, 75*time.Millisecond)
	defer stop()
	other, err := profile.LockArtifacts(wait)
	release()
	if other != nil {
		other()
		t.Fatal("another handle acquired the held artifact lock")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait for held lock: %v", err)
	}
	other, err = profile.LockArtifacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	other()
}

func TestArtifactLockSurvivesWriterExit(t *testing.T) {
	const childRoot = "KIT_TEST_PROFILE_ARTIFACT_LOCK_ROOT"
	const childExit = 42
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if root := os.Getenv(childRoot); root != "" {
		if _, err := testArtifactLockProfile(root).LockArtifacts(ctx); err != nil {
			t.Fatal(err)
		}
		os.Exit(childExit) // Exit without running the release function.
	}

	root := t.TempDir()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestArtifactLockSurvivesWriterExit$")
	child.Env = append(os.Environ(), childRoot+"="+root)
	output, err := child.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != childExit {
		t.Fatalf("lock holder did not exit as expected: %v\n%s", err, output)
	}
	release, err := testArtifactLockProfile(root).LockArtifacts(ctx)
	if err != nil {
		t.Fatalf("acquire lock after owner exited: %v", err)
	}
	release()
}

func testArtifactLockProfile(root string) *Profile {
	return &Profile{Mode: External, ArtifactRoot: root, configBase: root}
}
