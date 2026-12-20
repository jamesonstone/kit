//go:build unix

package worktreeprep

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const trustedLoader = "export KIT_DIRENV_TEST=ready\n"

func addDirenvWorktree(t *testing.T, fixture repositoryFixture, name string, args ...string) string {
	t.Helper()
	path := filepath.Join(fixture.root, name)
	argv := append([]string{"worktree", "add"}, args...)
	gitCommand(t, fixture.primary, append(argv, path)...)
	return path
}

func writeDirenvTrust(t *testing.T, fixture repositoryFixture, loader string) string {
	t.Helper()
	path := filepath.Join(fixture.root, "direnv-trust.json")
	policy := map[string]string{resolvedPath(fixture.primary): fmt.Sprintf("%x", sha256.Sum256([]byte(loader)))}
	content, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	writeDirenvFixture(t, path, string(content))
	return path
}

func writeDirenvFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareDirenvRejectsBadTargetsBeforeCallingDirenv(t *testing.T) {
	fixture := newRepositoryFixture(t)
	good := addDirenvWorktree(t, fixture, "good", "-b", "good")
	missing := addDirenvWorktree(t, fixture, "missing", "-b", "missing")
	unrelated := addDirenvWorktree(t, newRepositoryFixture(t), "unrelated", "-b", "unrelated")
	changed := addDirenvWorktree(t, fixture, "changed", "-b", "changed")
	detached := addDirenvWorktree(t, fixture, "detached", "--detach")
	writeDirenvFixture(t, filepath.Join(good, ".envrc"), trustedLoader)
	writeDirenvFixture(t, filepath.Join(unrelated, ".envrc"), trustedLoader)
	writeDirenvFixture(t, filepath.Join(changed, ".envrc"), "# changed\n")
	writeDirenvFixture(t, filepath.Join(detached, ".envrc"), trustedLoader)
	policy := writeDirenvTrust(t, fixture, trustedLoader)
	fixture.preparer.run = func(ctx context.Context, cwd, name string, args ...string) ([]byte, error) {
		if name == "direnv" {
			t.Fatalf("ran direnv before validating all targets: %s %v", cwd, args)
		}
		return runCommand(ctx, cwd, name, args...)
	}
	for _, test := range []struct {
		path string
		want string
	}{
		{changed, "checksum mismatch"},
		{missing, "cannot inspect"},
		{unrelated, "requires a linked worktree"},
		{detached, "on a branch"},
		{fixture.primary, "requires a linked worktree"},
		{t.TempDir(), "requires a linked worktree"},
	} {
		t.Run(filepath.Base(test.path), func(t *testing.T) {
			targets := []DirenvTarget{{fixture.primary, good}, {fixture.primary, test.path}}
			err := fixture.preparer.PrepareDirenv(t.Context(), policy, targets)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
	if err := fixture.preparer.PrepareDirenv(t.Context(), policy, []DirenvTarget{{changed, changed}}); err != nil {
		t.Fatalf("unenrolled repository: %v", err)
	}
}

func TestPrepareDirenvNativeApprovalOnLinkedLoader(t *testing.T) {
	direnv, err := exec.LookPath("direnv")
	if err != nil {
		t.Skip("direnv binary unavailable")
	}
	fixture := newRepositoryFixture(t)
	t.Setenv("DIRENV_CONFIG", filepath.Join(fixture.root, "direnv-config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(fixture.root, "direnv-data"))
	t.Setenv("DIRENV_DIR", "")
	t.Setenv("DIRENV_FILE", "")
	t.Setenv("DIRENV_WATCHES", "")
	t.Setenv("DIRENV_DIFF", "")
	version, err := runCommand(t.Context(), fixture.root, direnv, "version")
	if err != nil || strings.TrimSpace(string(version)) != "2.37.1" {
		t.Skipf("native adapter integration requires direnv 2.37.1, got %q (%v)", version, err)
	}
	target := resolvedPath(addDirenvWorktree(t, fixture, "linked", "-b", "linked"))
	source := filepath.Join(fixture.primary, ".envrc")
	writeDirenvFixture(t, source, trustedLoader)
	if err := os.Symlink(source, filepath.Join(target, ".envrc")); err != nil {
		t.Fatal(err)
	}
	policy := writeDirenvTrust(t, fixture, trustedLoader)
	targets := []DirenvTarget{{fixture.primary, target}}
	prepare := func() error { return fixture.preparer.PrepareDirenv(t.Context(), policy, targets) }
	if err := prepare(); err != nil {
		t.Fatal(err)
	}
	if err := prepare(); err != nil {
		t.Fatalf("repeated approval: %v", err)
	}
	output, err := runCommand(t.Context(), target, direnv, "exec", ".", "/bin/sh", "-c", "printf %s \"$KIT_DIRENV_TEST\"")
	if err != nil || !strings.HasSuffix(string(output), "ready") {
		t.Fatalf("native activation: %s, %v", output, err)
	}
	writeDirenvFixture(t, source, "export KIT_DIRENV_TEST=changed\n")
	output, err = runCommand(t.Context(), target, direnv, "exec", ".", "/bin/sh", "-c", "printf %s \"$KIT_DIRENV_TEST\"")
	if err == nil || strings.Contains(string(output), "changed") {
		t.Fatalf("native direnv did not block changed loader: %s, %v", output, err)
	}
	if err := prepare(); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("changed loader earned approval: %v", err)
	}
	writeDirenvFixture(t, source, trustedLoader)
	if output, err := runCommand(t.Context(), target, direnv, "deny", target); err != nil {
		t.Fatalf("native denial: %s, %v", output, err)
	}
	if err := prepare(); err == nil || !strings.Contains(err.Error(), "explicitly denied") {
		t.Fatalf("overrode native denial: %v", err)
	}
}

func TestReadDirenvTrustRejectsUntrustedPaths(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"symlink", "writable-file", "writable-parent"} {
		t.Run(name, func(t *testing.T) {
			folder := filepath.Join(root, name)
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(folder, "direnv-trust.json")
			switch name {
			case "symlink":
				other := filepath.Join(folder, "other")
				writeDirenvFixture(t, other, "{}")
				if err := os.Symlink(other, path); err != nil {
					t.Fatal(err)
				}
			case "writable-file":
				writeDirenvFixture(t, path, "{}")
				if err := os.Chmod(path, 0o622); err != nil {
					t.Fatal(err)
				}
			case "writable-parent":
				writeDirenvFixture(t, path, "{}")
				if err := os.Chmod(folder, 0o777); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := readDirenvTrust(path); err == nil {
				t.Fatalf("accepted policy from an untrusted %s", name)
			}
		})
	}
}

func TestPrepareDirenvUnsupportedVersionLeavesManualApproval(t *testing.T) {
	fixture := newRepositoryFixture(t)
	t.Setenv("XDG_DATA_HOME", filepath.Join(fixture.root, "data"))
	linked := resolvedPath(addDirenvWorktree(t, fixture, "linked", "-b", "linked"))
	path := filepath.Join(linked, ".envrc")
	writeDirenvFixture(t, path, trustedLoader)
	policy := writeDirenvTrust(t, fixture, trustedLoader)
	fixture.preparer.run = func(ctx context.Context, cwd, name string, args ...string) ([]byte, error) {
		if name != "direnv" {
			return runCommand(ctx, cwd, name, args...)
		}
		switch args[0] {
		case "status":
			return fmt.Appendf(nil, `{"state":{"foundRC":{"path":%q,"allowed":1}}}`, path), nil
		case "version":
			return []byte("99.0.0\n"), nil
		default:
			t.Fatalf("unexpected direnv action: %v", args)
			return nil, nil
		}
	}
	err := fixture.preparer.PrepareDirenv(t.Context(), policy, []DirenvTarget{{fixture.primary, linked}})
	if err == nil || !strings.Contains(err.Error(), "manually") {
		t.Fatalf("expected manual approval guidance for unsupported version, got %v", err)
	}
	if _, err := os.Lstat(os.Getenv("XDG_DATA_HOME")); !os.IsNotExist(err) {
		t.Fatalf("unsupported version wrote approval state: %v", err)
	}
}

func TestPublishDirenvAllowRequiresAbsoluteDataDirectory(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "relative-data")
	if _, err := publishDirenvAllow(t.TempDir(), "/fixture/.envrc", "test-key"); err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Fatalf("expected relative native data directory to be rejected, got %v", err)
	}
}
