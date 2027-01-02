package projectprofile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckoutLocalProfileRejectsTrackedOrOccupiedStorage(t *testing.T) {
	for _, tracked := range []bool{false, true} {
		label := "untracked"
		if tracked {
			label = "tracked"
		}
		t.Run(label, func(t *testing.T) {
			root := testCheckout(t, "example/project")
			dir := filepath.Join(root, localRoot)
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "existing")
			if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
				t.Fatal(err)
			}
			if tracked {
				gitTest(t, root, "add", "-f", "--", filepath.ToSlash(filepath.Join(localRoot, "existing")))
				gitTest(t, root, "commit", "-m", "Synthetic conflicting asset")
			}
			if _, err := enroll(root, CheckoutLocal, testGitHub); err == nil {
				t.Fatal("an occupied checkout storage path was accepted")
			}
			if actual, err := os.ReadFile(path); err != nil || string(actual) != "existing" {
				t.Fatalf("existing project content changed: %q, %v", actual, err)
			}
			if p, err := resolve(root, unexpectedVerification(t)); err != nil || p != nil {
				t.Fatalf("failed enrollment left an active binding: %+v, %v", p, err)
			}
		})
	}
}

func TestProjectStorageRejectsLinks(t *testing.T) {
	for _, mode := range []Mode{CheckoutLocal, External} {
		t.Run(string(mode), func(t *testing.T) {
			root := testCheckout(t, "example/project")
			outside := t.TempDir()
			p, err := enroll(root, mode, testGitHub)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(p.ArtifactRoot); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, p.ArtifactRoot); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			if err := p.EnsureStorage(); err == nil {
				t.Fatal("symlink escaped the selected storage root")
			}
			if _, err := resolve(root, unexpectedVerification(t)); err == nil {
				t.Fatal("profile accepted a linked working lane")
			}
			files, err := os.ReadDir(outside)
			if err != nil || len(files) != 0 {
				t.Fatalf("unexpected files outside storage: %v, %v", files, err)
			}
		})
	}
}

func TestEnrollmentRejectsGlobalStorageInsideCheckout(t *testing.T) {
	root := testCheckout(t, "example/project")
	inside := filepath.Join(root, "configuration")
	t.Setenv("XDG_CONFIG_HOME", inside)
	if _, err := enroll(root, External, testGitHub); err == nil {
		t.Fatal("external mode would write its Kit project inside the checkout")
	}
	assertMissing(t, inside)
}

func TestParseGitHubOrigin(t *testing.T) {
	for _, url := range []string{
		"git@github.com:Example/Trial.git",
		"ssh://git@github.com/Example/Trial.git",
		"https://github.com/Example/Trial",
	} {
		if name, err := parseOrigin(url); err != nil || name != "Example/Trial" {
			t.Errorf("parse %q: %s, %v", url, name, err)
		}
	}
	for _, url := range []string{
		"https://elsewhere.example/Example/Trial",
		"https://github.com.elsewhere.example/Example/Trial",
		"https://github.com@elsewhere.example/Example/Trial",
		"https://github.com/Example/Trial/other",
		"https://github.com/Example/..",
		"https://github.com/Example/Trial?invalid=true",
	} {
		if _, err := parseOrigin(url); err == nil {
			t.Errorf("accepted unexpected origin format %q", url)
		}
	}
}

func TestEnrollmentRejectsGlobalStorageInAnotherLinkedWorktree(t *testing.T) {
	root := testCheckout(t, "example/project")
	sibling := filepath.Join(t.TempDir(), "sibling")
	gitTest(t, root, "worktree", "add", "-b", "sibling", sibling)
	base := filepath.Join(sibling, "local-config")
	t.Setenv("XDG_CONFIG_HOME", base)
	if _, err := enroll(root, External, testGitHub); err == nil {
		t.Fatal("external enrollment would write to a sibling worktree")
	}
	assertMissing(t, base)
}

func TestCheckoutLocalRejectsTrackedPrimaryStorageFromLinkedWorktree(t *testing.T) {
	primary := testCheckout(t, "example/project")
	linked := filepath.Join(t.TempDir(), "lane")
	gitTest(t, primary, "worktree", "add", "-b", "linked", linked)
	occupied := filepath.Join(primary, localRoot, "project")
	if err := os.MkdirAll(occupied, 0700); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(occupied, "existing")
	if err := os.WriteFile(existing, []byte("tracked"), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, primary, "add", "-f", "--", filepath.ToSlash(filepath.Join(localRoot, "project", "existing")))
	gitTest(t, primary, "commit", "-m", "Primary-only fixture")
	if _, err := enroll(linked, CheckoutLocal, testGitHub); err == nil {
		t.Fatal("linked checkout accepted the primary worktree's tracked storage")
	}
	assertMissing(t, filepath.Join(linked, localRoot))
	if data, err := os.ReadFile(existing); err != nil || string(data) != "tracked" {
		t.Fatalf("primary file changed: %s, %v", data, err)
	}
}

func TestProjectStorageRejectsWorktreeOverlap(t *testing.T) {
	for _, name := range []string{"artifact root", "working root", "archive in checkout-local mode"} {
		t.Run(name, func(t *testing.T) {
			root := testCheckout(t, "example/project")
			mode := External
			if name == "archive in checkout-local mode" {
				mode = CheckoutLocal
			}
			profile, err := enroll(root, mode, testGitHub)
			if err != nil {
				t.Fatal(err)
			}
			worktree := profile.ArtifactRoot
			if name == "working root" {
				worktree = filepath.Join(profile.WorkingRoot, "nested")
			}
			if mode == CheckoutLocal {
				worktree = filepath.Join(profile.ProjectDir, "spec-archive")
			}
			gitTest(t, root, "worktree", "add", "-b", "overlap", worktree)
			if err := profile.EnsureStorage(); err == nil {
				t.Fatal("accepted a worktree inside external storage")
			}
			if _, err := resolve(root, unexpectedVerification(t)); err == nil {
				t.Fatal("resolved a profile whose storage overlaps a worktree")
			}
		})
	}
}

func TestEnrollmentRejectsHardLinkedExclude(t *testing.T) {
	root := testCheckout(t, "example/project")
	readme := filepath.Join(root, "README.md")
	const content = "Existing project guidance.\n"
	if err := os.WriteFile(readme, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", "--", "README.md")
	gitTest(t, root, "commit", "-m", "Tracked project fixture")
	checkout, err := inspectCheckout(root)
	if err != nil {
		t.Fatal(err)
	}
	exclude := filepath.Join(checkout.common, "info", "exclude")
	if err := os.Remove(exclude); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.Link(readme, exclude); err != nil {
		t.Skipf("hard link unavailable: %v", err)
	}
	if _, err := enroll(root, CheckoutLocal, testGitHub); err == nil {
		t.Fatal("appended an exclusion to a hard-linked file")
	}
	after, err := os.ReadFile(readme)
	if err != nil || string(after) != content {
		t.Fatalf("tracked README changed: %q, %v", after, err)
	}
	assertMissing(t, filepath.Join(root, localRoot))
}
