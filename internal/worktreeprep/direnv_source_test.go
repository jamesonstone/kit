//go:build darwin || linux || dragonfly || freebsd || netbsd || openbsd

package worktreeprep

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareDirenvFromNativePrimaryApproval(t *testing.T) {
	direnv, err := exec.LookPath("direnv")
	if err != nil {
		t.Skip("direnv binary unavailable")
	}
	fixture := newRepositoryFixture(t)
	config := filepath.Join(fixture.root, "direnv-config")
	data := filepath.Join(fixture.root, "direnv-data")
	t.Setenv("DIRENV_CONFIG", config)
	t.Setenv("XDG_DATA_HOME", data)
	for _, key := range []string{"DIRENV_DIR", "DIRENV_FILE", "DIRENV_WATCHES", "DIRENV_DIFF"} {
		t.Setenv(key, "")
	}
	version, err := runCommand(t.Context(), fixture.root, direnv, "version")
	if err != nil || strings.TrimSpace(string(version)) != "2.37.1" {
		t.Skipf("native adapter integration requires direnv 2.37.1, got %q (%v)", version, err)
	}
	first := resolvedPath(addDirenvWorktree(t, fixture, "first", "-b", "first"))
	second := resolvedPath(addDirenvWorktree(t, fixture, "second", "-b", "second"))
	detached := resolvedPath(addDirenvWorktree(t, fixture, "detached", "--detach"))
	unrelated := resolvedPath(addDirenvWorktree(t, newRepositoryFixture(t), "unrelated", "-b", "unrelated"))
	separate := resolvedPath(addDirenvWorktree(t, fixture, "separate", "-b", "separate"))
	primary := resolvedPath(fixture.primary)
	source := filepath.Join(primary, ".envrc")
	separateLoader := filepath.Join(separate, ".envrc")
	writeDirenvFixture(t, source, trustedLoader)
	writeDirenvFixture(t, separateLoader, trustedLoader)
	for _, path := range []string{first, detached, unrelated} {
		if err := os.Symlink(source, filepath.Join(path, ".envrc")); err != nil {
			t.Fatal(err)
		}
	}
	relative, err := filepath.Rel(second, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(relative, filepath.Join(second, ".envrc")); err != nil {
		t.Fatal(err)
	}
	policy := filepath.Join(fixture.root, "policy.json")
	writeDirenvFixture(t, policy, fmt.Sprintf(`{%q:"source-approved"}`, primary))
	if err := os.Mkdir(config, 0o700); err != nil {
		t.Fatal(err)
	}
	writeDirenvFixture(t, filepath.Join(config, "direnv.toml"), fmt.Sprintf("[whitelist]\nexact = [%q]\n", source))
	check := func(dir string, want int) {
		t.Helper()
		status, err := fixture.preparer.direnvStatus(t.Context(), direnvApproval{root: dir, path: filepath.Join(dir, ".envrc")})
		if err != nil || status.allowed != want {
			t.Fatalf("direnv status for %s = %+v (%v), want %d", dir, status, err, want)
		}
	}
	native := func(action, dir string) {
		t.Helper()
		if output, err := runCommand(t.Context(), dir, direnv, action, dir); err != nil {
			t.Fatalf("direnv %s: %s (%v)", action, output, err)
		}
	}
	prepare := func(want string, dirs ...string) {
		t.Helper()
		var targets []DirenvTarget
		for _, dir := range dirs {
			targets = append(targets, DirenvTarget{primary, dir})
		}
		err := fixture.preparer.PrepareDirenv(t.Context(), policy, targets)
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Fatalf("prepare error = %v, want %q", err, want)
		}
	}
	check(primary, direnvAllowed) // Whitelist alone is insufficient.
	prepare("no explicit direnv approval", first, second)
	check(first, direnvNotAllowed)
	check(second, direnvNotAllowed)
	native("allow", primary)
	prepare("registered worktree on a branch", first, detached)
	prepare("linked worktree of", first, unrelated)
	prepare("direct symlink", first, separate)
	check(first, direnvNotAllowed) // No writes before the full batch validates.
	check(separate, direnvNotAllowed)
	prepare("", first, second)
	check(first, direnvAllowed)
	check(second, direnvAllowed)
	const updated = "export KIT_DIRENV_TEST=updated\n"
	writeDirenvFixture(t, source, updated)
	prepare("no explicit direnv approval", first, second)
	check(first, direnvNotAllowed)
	check(second, direnvNotAllowed)
	native("allow", primary)
	prepare("", first, second)
	check(first, direnvAllowed)
	check(second, direnvAllowed)

	native("deny", primary)
	prepare("explicitly denied", first)
	check(first, direnvAllowed) // No implicit revoke of an existing path approval.
	check(primary, direnvDenied)
	native("allow", primary)
	native("deny", second)
	prepare("explicitly denied", second)
	check(second, direnvDenied)
	prepare("", first)
	check(first, direnvAllowed)

	contents, err := os.ReadFile(separateLoader)
	if err != nil || string(contents) != trustedLoader {
		t.Fatalf("separate worktree loader changed: %q (%v)", contents, err)
	}
	check(separate, direnvNotAllowed)
}

func TestPublishValidatedSourceApprovalRollsBackOnlyNewRecords(t *testing.T) {
	root := resolvedPath(t.TempDir())
	t.Setenv("XDG_DATA_HOME", root)
	const key = "test-approval"
	record := direnvSourceApproval{configDir: root, targetKey: key, targetStatus: direnvAllowed}
	path := filepath.Join(root, ".envrc")
	dir, err := direnvAllowDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := makeTrustedDir(dir); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, key)
	reject := func() (direnvSourceApproval, error) {
		return direnvSourceApproval{}, fmt.Errorf("final loader validation rejected")
	}
	accept := func() (direnvSourceApproval, error) { return record, nil }

	if err := publishValidatedSourceApproval(t.Context(), record, path, reject); err == nil {
		t.Fatal("expected final validation to reject new approval")
	}
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		t.Fatalf("new approval survived rejection: %v", err)
	}
	if err := publishValidatedSourceApproval(t.Context(), record, path, accept); err != nil {
		t.Fatal(err)
	}
	if err := publishValidatedSourceApproval(t.Context(), record, path, reject); err == nil {
		t.Fatal("expected final validation to reject despite existing approval")
	}
	if content, err := os.ReadFile(marker); err != nil || string(content) != path+"\n" {
		t.Fatalf("pre-existing approval changed: %q (%v)", content, err)
	}
}
