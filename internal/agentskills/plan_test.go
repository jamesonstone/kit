package agentskills

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPlanCreatesPortableLinksAndPreservesGuide(t *testing.T) {
	root := t.TempDir()
	writePlanFixture(t, root, GuidePath, "Customized guide.")
	writePlanFixture(t, root, ".agents/skills/review/SKILL.md",
		formatTestBundle("name: review\ndescription: Review changes.\nhost-only: true"))
	resources := map[string]string{"references/checklist.md": "Reference.", "assets/example.txt": "Asset."}
	for name, data := range resources {
		writePlanFixture(t, root, ".agents/skills/review/"+name, data)
	}

	roots := []string{".claude/skills", "team/custom/skills"}
	changes, findings := Plan(root, roots)
	if len(findings) != 1 || !findings[0].Advisory || findings[0].Path != ".agents/skills/review/SKILL.md" {
		t.Fatalf("expected one host-extension advisory, got %+v", findings)
	}
	if len(changes) != len(roots) {
		t.Fatalf("expected one link per root, got %+v", changes)
	}
	for i := range changes {
		change := &changes[i]
		wantPath := roots[i] + "/review"
		target, err := filepath.Rel(filepath.FromSlash(roots[i]), filepath.FromSlash(".agents/skills/review"))
		if err != nil {
			t.Fatal(err)
		}
		if change.Path != wantPath || change.Target != filepath.ToSlash(target) || filepath.IsAbs(change.Target) {
			t.Fatalf("unexpected link plan: %+v", change)
		}
		assertPlanPathMissing(t, root, roots[i])
		if err := change.Apply(); err != nil {
			t.Fatal(err)
		}
		assertPlanLink(t, root, change.Path, change.Target)
		for name, data := range resources {
			assertPlanFile(t, root, change.Path+"/"+name, data)
		}
	}

	again, againFindings := Plan(root, roots)
	if len(again) != 0 || !reflect.DeepEqual(findings, againFindings) {
		t.Fatalf("repeated plan got changes %+v and findings %+v", again, againFindings)
	}
	assertPlanFile(t, root, GuidePath, "Customized guide.")
}

func TestPlanPreservesOccupiedDestinations(t *testing.T) {
	root := t.TempDir()
	bundles := []string{"broken", "correct", "directory", "file", "other", "wrong"}
	for _, name := range bundles {
		writePlanBundle(t, root, name)
	}
	const dest = ".claude/skills/"
	const relative = "../../.agents/skills/"
	writePlanFixture(t, root, dest+"directory/keep.txt", "Directory.")
	writePlanFixture(t, root, dest+"file", "File.")
	writePlanLink(t, root, dest+"broken", relative+"missing")
	writePlanLink(t, root, dest+"correct", "./"+relative+"correct")
	writePlanLink(t, root, dest+"wrong", relative+"correct")

	changes, findings := Plan(root, []string{".claude/skills"})
	if got, want := creationPaths(changes), []string{GuidePath, dest + "other"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got creation paths %q, want %q", got, want)
	}
	wantPaths := []string{dest + "broken", dest + "directory", dest + "file", dest + "wrong"}
	if len(findings) != len(wantPaths) {
		t.Fatalf("got findings %+v, want occupied paths %q", findings, wantPaths)
	}
	for i, finding := range findings {
		if finding.Path != wantPaths[i] || !strings.Contains(finding.Message, "destination is occupied") {
			t.Fatalf("unexpected collision finding %+v", finding)
		}
	}
	for i := range changes {
		if err := changes[i].Apply(); err != nil {
			t.Fatal(err)
		}
	}
	assertPlanLink(t, root, dest+"broken", relative+"missing")
	assertPlanLink(t, root, dest+"correct", "./"+relative+"correct")
	assertPlanLink(t, root, dest+"wrong", relative+"correct")
	assertPlanFile(t, root, dest+"directory/keep.txt", "Directory.")
	assertPlanFile(t, root, dest+"file", "File.")
}

func TestPlanRejectsUnsafeOrAmbiguousDiscoveryRoots(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writePlanBundle(t, root, "review")
	writePlanLink(t, root, "aliased", outside)

	configured := []string{
		outside, "../escape", ".git/hooks", ".GIT/info", ".agents", ".agents/skills/nested", ".",
		"nested", "nested/again", "same//skills", "./same/skills", "aliased/skills", ".safe/skills",
	}
	changes, findings := Plan(root, configured)
	if got, want := creationPaths(changes), []string{GuidePath, ".safe/skills/review"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got creation paths %q, want %q", got, want)
	}
	wantPaths := []string{
		".kit.yaml", ".kit.yaml", ".kit.yaml", ".kit.yaml", ".kit.yaml", ".kit.yaml", ".kit.yaml",
		"nested", "nested/again", "same/skills", "same/skills", "aliased/skills",
	}
	if len(findings) != len(wantPaths) {
		t.Fatalf("got findings %+v, want paths %q", findings, wantPaths)
	}
	for i, finding := range findings {
		if finding.Path != wantPaths[i] {
			t.Errorf("finding %d got path %q, want %q", i, finding.Path, wantPaths[i])
		}
	}
	assertPlanPathMissing(t, root, ".safe")
	assertPlanPathMissing(t, outside, "skills")
}

func TestPlanRejectsUnsafeCanonicalPathsAndChecksExactCase(t *testing.T) {
	outside := t.TempDir()
	writePlanFixture(t, outside, "SKILL.md", formatTestBundle("name: unsafe\ndescription: x"))
	t.Run("unsafe canonical root", func(t *testing.T) {
		root := t.TempDir()
		writePlanLink(t, root, ".agents/skills", outside)
		changes, findings := Plan(root, []string{".claude/skills"})
		if len(changes) != 0 || len(findings) != 1 || findings[0].Path != canonicalRoot {
			t.Fatalf("unexpected changes %+v and findings %+v", changes, findings)
		}
	})
	t.Run("unsafe bundles and mismatched case", func(t *testing.T) {
		root := t.TempDir()
		writePlanLink(t, root, ".agents/skills/alias", outside)
		writePlanLink(t, root, ".agents/skills/unsafe/SKILL.md", filepath.Join(outside, "SKILL.md"))
		writePlanFixture(t, root, ".agents/skills/miscased/skill.md", formatTestBundle("name: miscased\ndescription: x"))
		writePlanBundle(t, root, "valid")
		changes, findings := Plan(root, []string{".claude/skills"})
		if got, want := creationPaths(changes), []string{GuidePath, ".claude/skills/valid"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("got creation paths %q, want %q", got, want)
		}
		want := []Finding{
			{Path: ".agents/skills/alias/SKILL.md", Message: "cannot access bundle: \"alias\" must be a real directory"},
			{Path: ".agents/skills/miscased/SKILL.md", Message: "missing required SKILL.md"},
			{Path: ".agents/skills/unsafe/SKILL.md", Message: "SKILL.md must be a regular file"},
		}
		if !reflect.DeepEqual(findings, want) || !reflect.DeepEqual(Audit(root), want) {
			t.Fatalf("plan got findings %+v; audit got %+v; want %+v", findings, Audit(root), want)
		}
	})
}

func TestCreationRechecksFilesystemBeforeWriting(t *testing.T) {
	t.Run("changed parent", func(t *testing.T) {
		root := t.TempDir()
		outside := t.TempDir()
		writePlanBundle(t, root, "review")
		writePlanFixture(t, root, ".claude/skills/keep.txt", "Original.")
		change := planReviewLink(t, root)
		if err := os.Rename(filepath.Join(root, ".claude"), filepath.Join(root, "saved")); err != nil {
			t.Fatal(err)
		}
		writePlanLink(t, root, ".claude", outside)
		if err := change.Apply(); err == nil {
			t.Fatal("apply accepted a symlinked parent")
		}
		assertPlanPathMissing(t, outside, "skills")
		assertPlanFile(t, root, "saved/skills/keep.txt", "Original.")
	})
	t.Run("newly occupied", func(t *testing.T) {
		root := t.TempDir()
		writePlanBundle(t, root, "review")
		change := planReviewLink(t, root)
		writePlanFixture(t, root, change.Path, "Claimed after planning.")
		if err := change.Apply(); !errors.Is(err, os.ErrExist) {
			t.Fatalf("apply got %v, want an occupied destination error", err)
		}
		assertPlanFile(t, root, change.Path, "Claimed after planning.")
	})
	t.Run("canonical bundle changed", func(t *testing.T) {
		root := t.TempDir()
		writePlanBundle(t, root, "review")
		change := planReviewLink(t, root)
		writePlanFixture(t, root, ".agents/skills/review/SKILL.md", "No frontmatter.")
		if err := change.Apply(); err == nil {
			t.Fatal("apply linked a now-invalid bundle")
		}
		assertPlanPathMissing(t, root, ".claude")
	})
}

func planReviewLink(t *testing.T, root string) Creation {
	t.Helper()
	changes, findings := Plan(root, []string{".claude/skills"})
	if len(findings) != 0 || len(changes) != 2 || changes[0].Path != GuidePath || changes[1].Target == "" {
		t.Fatalf("expected guide and link, got changes %+v and findings %+v", changes, findings)
	}
	return changes[1]
}

func creationPaths(changes []Creation) []string {
	paths := make([]string, len(changes))
	for i, change := range changes {
		paths[i] = change.Path
	}
	return paths
}

func writePlanBundle(t *testing.T, root, name string) {
	t.Helper()
	writePlanFixture(t, root, ".agents/skills/"+name+"/SKILL.md", formatTestBundle("name: "+name+"\ndescription: x"))
}

func writePlanFixture(t *testing.T, root, relPath, data string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func writePlanLink(t *testing.T, root, relPath, target string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.FromSlash(target), path); err != nil {
		t.Fatal(err)
	}
}

func assertPlanPathMissing(t *testing.T, root, relPath string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(relPath))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%s unexpectedly exists or is inaccessible: %v", relPath, err)
	}
}

func assertPlanFile(t *testing.T, root, relPath, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relPath)))
	if err != nil || string(got) != want {
		t.Fatalf("%s got %q (%v), want %q", relPath, got, err, want)
	}
}

func assertPlanLink(t *testing.T, root, relPath, want string) {
	t.Helper()
	got, err := os.Readlink(filepath.Join(root, filepath.FromSlash(relPath)))
	if err != nil || filepath.ToSlash(got) != want {
		t.Fatalf("%s link target got %q (%v), want %q", relPath, got, err, want)
	}
}
