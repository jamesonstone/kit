package projectprofile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckoutLocalProfileIsolatesWorktrees(t *testing.T) {
	root := testCheckout(t, "example/project")
	profile, err := enroll(root, CheckoutLocal, testGitHub)
	if err != nil {
		t.Fatal(err)
	}
	if profile.ProjectID != "github.com/4242" || profile.Repo != "example/project" {
		t.Fatalf("unexpected project: %+v", profile)
	}
	if got, want := profile.ArtifactRoot, filepath.Join(profile.SourceRoot, localRoot, "project"); got != want {
		t.Fatalf("shared checkout-local artifacts = %s, want %s", got, want)
	}

	branches := []string{"local-one", "local-two"}
	var lanes []*Profile
	for _, branch := range branches {
		lane := filepath.Join(t.TempDir(), branch)
		gitTest(t, root, "worktree", "add", "-b", branch, lane)
		p, err := resolve(lane, unexpectedVerification(t))
		if err != nil {
			t.Fatal(err)
		}
		if p.ProjectDir != profile.ProjectDir || p.ArtifactRoot != profile.ArtifactRoot || p.Mode != CheckoutLocal {
			t.Fatalf("worktree loaded a different profile: %+v", p)
		}
		assertMissing(t, filepath.Join(lane, localRoot))
		if err := p.EnsureStorage(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p.WorkingRoot, "fixture.txt"), []byte(branch), 0600); err != nil {
			t.Fatal(err)
		}
		if status := gitTest(t, lane, "status", "--porcelain", "--untracked-files=all"); status != "" {
			t.Fatalf("Kit files escaped Git exclusion in %s: %s", branch, status)
		}
		lanes = append(lanes, p)
	}
	if lanes[0].LaneID == lanes[1].LaneID || lanes[0].WorkingRoot == lanes[1].WorkingRoot {
		t.Fatal("working specs from different branches share a storage lane")
	}
	exclude, err := os.ReadFile(filepath.Join(profile.commonDir, "info", "exclude"))
	if err != nil || strings.Count(string(exclude), excludePattern+"\n") != 1 {
		t.Fatalf("exclusion should be added once across linked worktrees: %v\n%s", err, exclude)
	}
	if err := os.WriteFile(filepath.Join(lanes[0].SourceRoot, ".gitignore"), []byte("!/.kit-local/\n/.kit-local/lanes/\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := lanes[0].VerifyStorage(); err == nil {
		t.Fatal("an overriding .gitignore rule must be reported")
	}

	detached := filepath.Join(t.TempDir(), "detached")
	gitTest(t, root, "worktree", "add", "--detach", detached, "HEAD")
	found, err := resolve(detached, unexpectedVerification(t))
	if err != nil || found == nil || found.ProjectDir != profile.ProjectDir || found.LaneID == profile.LaneID {
		t.Fatalf("detached archive discovery = %+v, %v", found, err)
	}
	assertMissing(t, filepath.Join(detached, localRoot))
}

func TestExternalProfileKeepsRepositoryUntouched(t *testing.T) {
	root := testCheckout(t, "example/project")
	ignored := filepath.Join(root, ".git", "info", "exclude")
	before, err := os.ReadFile(ignored)
	if err != nil {
		t.Fatal(err)
	}
	p, err := enroll(root, External, testGitHub)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := p.ArtifactRoot, filepath.Join(p.ProjectDir, "profile"); got != want {
		t.Fatalf("shared external artifacts = %s, want %s", got, want)
	}
	write := filepath.Join(p.WorkingRoot, "fixture.txt")
	if err := os.WriteFile(write, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	if rel, err := filepath.Rel(p.SourceRoot, write); err == nil && filepath.IsLocal(rel) {
		t.Fatalf("external artifact %s is in the checkout", write)
	}
	after, err := os.ReadFile(ignored)
	if err != nil || string(before) != string(after) {
		t.Fatalf("external mode changed Git exclusions: %v", err)
	}
	assertMissing(t, filepath.Join(root, localRoot))

	clone := initCheckout(t, "example/project")
	if ordinary, err := resolve(clone, unexpectedVerification(t)); ordinary != nil || err != nil {
		t.Fatalf("an ordinary clone should not opt in through its remote: %+v, %v", ordinary, err)
	}
	other, err := enroll(clone, External, testGitHub)
	if err != nil || p.ProjectDir != other.ProjectDir || p.ArtifactRoot != other.ArtifactRoot || p.WorkingRoot == other.WorkingRoot {
		t.Fatalf("re-enrolled project does not preserve archive and separate lanes: %+v, %v", other, err)
	}
}

func TestProfileReverifiesOriginChanges(t *testing.T) {
	root := testCheckout(t, "example/project")
	p, err := enroll(root, External, testGitHub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := enroll(root, CheckoutLocal, testGitHub); err == nil {
		t.Fatal("mode change would strand the existing work lane")
	}
	assertMissing(t, filepath.Join(root, localRoot))

	gitTest(t, root, "remote", "set-url", "origin", "https://github.com/example/renamed.git")
	renamed, err := resolve(root, testGitHub)
	if err != nil || renamed == nil || renamed.Repo != "example/renamed" || renamed.ProjectDir != p.ProjectDir {
		t.Fatalf("verified rename lost the archive identity: %+v, %v", renamed, err)
	}
	registered, err := enroll(root, External, testGitHub)
	if err != nil || registered.ProjectDir != p.ProjectDir {
		t.Fatalf("confirmed rename could not update the binding: %+v, %v", registered, err)
	}
	if _, err := resolve(root, unexpectedVerification(t)); err != nil {
		t.Fatal(err)
	}
	forked := func(_, name string) (repository, error) {
		return repository{ID: 777, Name: name}, nil
	}
	gitTest(t, root, "remote", "set-url", "origin", "git@github.com:example/fork.git")
	if _, err := resolve(root, forked); err == nil {
		t.Fatal("different repository must not inherit enrollment")
	}
}

func testCheckout(t *testing.T, repo string) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	return initCheckout(t, repo)
}

func initCheckout(t *testing.T, repo string) string {
	t.Helper()
	path := t.TempDir()
	gitTest(t, path, "init", "-b", "main")
	gitTest(t, path, "config", "user.email", "kit-fixtures@example.com")
	gitTest(t, path, "config", "user.name", "Kit Fixtures")
	gitTest(t, path, "config", "commit.gpgsign", "false")
	gitTest(t, path, "commit", "--allow-empty", "-m", "Synthetic fixture")
	gitTest(t, path, "remote", "add", "origin", "git@github.com:"+repo+".git")
	return path
}

func gitTest(t *testing.T, root string, args ...string) string {
	t.Helper()
	result, err := run(root, "git", args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(result)
}

func unexpectedVerification(t *testing.T) verifyRepository {
	t.Helper()
	return func(_, name string) (repository, error) {
		t.Helper()
		return repository{}, fmt.Errorf("unexpected GitHub lookup for %s", name)
	}
}

func testGitHub(_, name string) (repository, error) {
	return repository{ID: 4242, Name: name}, nil
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s absent: %v", path, err)
	}
}
