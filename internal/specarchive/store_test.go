package specarchive

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	firstHead  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	secondHead = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	mergeOID   = "cccccccccccccccccccccccccccccccccccccccc"
)

type fixture struct {
	store    *Store
	root     string
	specPath string
	pr       pullRequest
	branch   string
	head     string
	dirty    bool
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	projectDir := filepath.Join(root, "123")
	if err := os.Mkdir(projectDir, 0700); err != nil {
		t.Fatal(err)
	}
	store, err := Open(projectDir, "owner/project", "github.com/123")
	if err != nil {
		t.Fatal(err)
	}
	repository := prRepo{ID: 123, Name: "owner/project"}
	f := &fixture{
		store: store, root: root, specPath: filepath.Join(root, "SPEC.md"),
		branch: "GH-10", head: firstHead,
		pr: pullRequest{Number: 16, State: "open", MergeOID: mergeOID,
			Head: prRef{Name: "GH-10", OID: firstHead, Repo: repository},
			Base: prRef{Name: "main", OID: secondHead, Repo: repository},
		},
	}
	store.run = func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
		if dir != f.root {
			t.Fatalf("unexpected command directory %s", dir)
		}
		switch {
		case name == "gh" && reflect.DeepEqual(args, []string{"api", "--hostname", "github.com", "repos/owner/project/pulls/16"}):
			return json.Marshal(f.pr)
		case name == "git" && reflect.DeepEqual(args, []string{"symbolic-ref", "--quiet", "HEAD"}):
			return []byte("refs/heads/" + f.branch + "\n"), nil
		case name == "git" && reflect.DeepEqual(args, []string{"rev-parse", "--verify", "HEAD"}):
			return []byte(f.head + "\n"), nil
		case name == "git" && reflect.DeepEqual(args, []string{"diff", "--quiet", "HEAD", "--"}):
			if f.dirty {
				return nil, errors.New("modified tracked file")
			}
			return nil, nil
		default:
			t.Fatalf("unexpected command %s %q", name, args)
			return nil, nil
		}
	}
	f.writeSpec(t, "# Spec\n\nFirst revision.\n")
	return f
}

func (f *fixture) writeSpec(t *testing.T, markdown string) {
	t.Helper()
	if err := os.WriteFile(f.specPath, []byte(markdown), 0600); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) merge() {
	f.pr.State = "closed"
	f.pr.Merged = true
	f.pr.MergedAt = time.Unix(100, 0).UTC()
}

func TestSnapshotAndArchiveExactReviewedMarkdown(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.store.Snapshot(ctx, f.root, 16, f.specPath); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Lookup("16"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pending snapshot exposed as archive: %v", err)
	}
	if _, err := f.store.Archive(ctx, f.root, 16); err == nil {
		t.Fatal("accepted an open PR's synthetic merge revision")
	}
	const updated = "# Spec\n\nProcedure with trailing spaces.  \n\n"
	f.writeSpec(t, updated)
	for range 2 {
		if err := f.store.Snapshot(ctx, f.root, 16, f.specPath); err != nil {
			t.Fatal(err)
		}
	}
	f.merge()
	f.writeSpec(t, "# Spec\n\nUnreviewed scratch edit.\n")
	first, err := f.store.Archive(ctx, f.root, 16)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := f.store.Archive(ctx, f.root, 16)
	if err != nil || !reflect.DeepEqual(first, retry) {
		t.Fatalf("archive retry changed record: %+v: %v", retry, err)
	}
	if first.HeadOID != firstHead || first.MergeOID != mergeOID || first.HeadBranch != "GH-10" || string(first.Markdown) != updated {
		t.Fatalf("incorrect archive: %+v", first)
	}
	if onDisk, err := os.ReadFile(first.Path); err != nil || string(onDisk) != updated {
		t.Fatalf("archive Markdown was not preserved: %q, %v", onDisk, err)
	}
	newWorktree, err := Open(f.store.projectDir, "owner/renamed", "github.com/123")
	if err != nil {
		t.Fatal(err)
	}
	newWorktree.run = func(context.Context, string, string, ...string) ([]byte, error) {
		t.Fatal("archive lookup tried to start a process")
		return nil, nil
	}
	for _, ref := range []string{"16", mergeOID} {
		got, err := newWorktree.Lookup(ref)
		if err != nil || !reflect.DeepEqual(first, got) {
			t.Fatalf("lookup %q: %+v, %v", ref, got, err)
		}
	}
}

func TestArchiveRejectsMovedHeadUntilNewSnapshot(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.store.Snapshot(ctx, f.root, 16, f.specPath); err != nil {
		t.Fatal(err)
	}
	f.pr.Head.OID = secondHead
	f.merge()
	if _, err := f.store.Archive(ctx, f.root, 16); err == nil || !strings.Contains(err.Error(), secondHead) {
		t.Fatalf("archiving stale head: %v", err)
	}
	f.pr.State, f.pr.Merged, f.pr.MergedAt = "open", false, time.Time{}
	f.head = secondHead
	if err := f.store.Snapshot(ctx, f.root, 16, f.specPath); err != nil {
		t.Fatal(err)
	}
	f.merge()
	got, err := f.store.Archive(ctx, f.root, 16)
	if err != nil || got.HeadOID != secondHead {
		t.Fatalf("archive after updated snapshot: %+v, %v", got, err)
	}
}

func TestSnapshotRejectsWrongIdentityBranchAndRevision(t *testing.T) {
	cases := map[string]func(*fixture){
		"fork":               func(f *fixture) { f.pr.Head.Repo.ID = 124 },
		"foreign base":       func(f *fixture) { f.pr.Base.Repo.Name = "other/project" },
		"other PR":           func(f *fixture) { f.pr.Number = 17 },
		"other branch":       func(f *fixture) { f.branch = "GH-99" },
		"other head":         func(f *fixture) { f.head = secondHead },
		"dirty tracked code": func(f *fixture) { f.dirty = true },
		"draft":              func(f *fixture) { f.pr.Draft = true },
		"closed":             func(f *fixture) { f.pr.State = "closed" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			change(f)
			if err := f.store.Snapshot(context.Background(), f.root, 16, f.specPath); err == nil {
				t.Fatal("invalid association accepted")
			}
			if _, err := os.Stat(filepath.Join(f.store.projectDir, archiveDir)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("failed snapshot created archive files: %v", err)
			}
		})
	}
}

func TestArchiveRejectsUnmergedAndDetectsCorruption(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.store.Snapshot(ctx, f.root, 16, f.specPath); err != nil {
		t.Fatal(err)
	}
	f.pr.State = "closed"
	if _, err := f.store.Archive(ctx, f.root, 16); err == nil {
		t.Fatal("archived a closed, unmerged PR")
	}
	f.merge()
	got, err := f.store.Archive(ctx, f.root, 16)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(got.Path, []byte("edited unexpectedly"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Lookup("16"); err == nil {
		t.Fatal("returned corrupted Markdown")
	}
	if _, err := f.store.Archive(ctx, f.root, 16); err == nil {
		t.Fatal("overwrote a corrupted archive")
	}
}

func TestArchiveRejectsLinkedSpecAndStore(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	spec := filepath.Join(t.TempDir(), specFile)
	if err := os.Symlink(f.specPath, spec); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := f.store.Snapshot(ctx, f.root, 16, spec); err == nil {
		t.Fatal("snapshot followed linked spec")
	}
	external := t.TempDir()
	if err := os.Symlink(external, filepath.Join(f.store.projectDir, archiveDir)); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Snapshot(ctx, f.root, 16, f.specPath); err == nil {
		t.Fatal("snapshot followed linked archive location")
	}
	if files, err := os.ReadDir(external); err != nil || len(files) != 0 {
		t.Fatalf("linked archive location changed: %v, %v", files, err)
	}
}
