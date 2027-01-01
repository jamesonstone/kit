// Package specarchive stores local spec snapshots associated with verified GitHub pull requests.
package specarchive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	archiveDir  = "spec-archive"
	maxSpecSize = 8 * 1024 * 1024
)

type Store struct {
	projectDir string
	repo       string
	repoID     int64
	run        commandRunner
}

// Record identifies the GitHub change associated with the locally archived Markdown.
type Record struct {
	PR         int    `json:"pr"`
	Repository string `json:"repository"`
	RepoID     int64  `json:"repository_id"`
	HeadBranch string `json:"head_branch"`
	HeadOID    string `json:"head_oid"`
	MergeOID   string `json:"merge_oid,omitempty"`
	Digest     string `json:"digest"`
	Path       string `json:"-"`
	Markdown   []byte `json:"-"`
}

type pending struct {
	Record
	Spec []byte `json:"markdown"`
}

// Open selects an enrolled project's archive without creating files or contacting GitHub.
func Open(projectDir, repository, projectID string) (*Store, error) {
	repoIDText, github := strings.CutPrefix(projectID, "github.com/")
	repoID, err := strconv.ParseInt(repoIDText, 10, 64)
	if !filepath.IsAbs(projectDir) || !repositoryName.MatchString(repository) ||
		strings.HasSuffix(repository, "/.") || strings.HasSuffix(repository, "/..") ||
		!github || err != nil || repoID < 1 || strconv.FormatInt(repoID, 10) != repoIDText {
		return nil, errors.New("a verified GitHub project identity and absolute Kit project directory are required")
	}
	return &Store{projectDir: filepath.Clean(projectDir), repo: repository, repoID: repoID, run: runCommand}, nil
}

// Snapshot copies the owned working SPEC.md for the current, reviewable PR head.
func (s *Store) Snapshot(ctx context.Context, sourceRoot string, number int, specPath string) error {
	pr, err := s.readPR(ctx, sourceRoot, number)
	if err != nil {
		return err
	}
	if pr.State != "open" || pr.Merged || pr.Draft {
		return fmt.Errorf("PR %d must be open and ready for review before recording a spec snapshot", number)
	}
	if err := s.verifyCheckoutHead(ctx, sourceRoot, pr); err != nil {
		return err
	}
	spec, err := readSpec(specPath)
	if err != nil {
		return err
	}
	r := Record{
		PR: number, Repository: pr.Base.Repo.Name, RepoID: s.repoID,
		HeadBranch: pr.Head.Name, HeadOID: pr.Head.OID, Digest: digest(spec),
	}
	return s.writeSnapshot(pending{Record: r, Spec: spec})
}

// Archive publishes the snapshot for the provider-confirmed merged PR head.
// The operation is retryable and leaves a previously archived snapshot immutable.
func (s *Store) Archive(ctx context.Context, sourceRoot string, number int) (Record, error) {
	pr, err := s.readPR(ctx, sourceRoot, number)
	if err != nil {
		return Record{}, err
	}
	if !pr.Merged || pr.MergedAt.IsZero() || pr.State != "closed" || !fullOID.MatchString(pr.MergeOID) {
		return Record{}, fmt.Errorf("PR %d has no provider-confirmed merge commit", number)
	}
	if archived, err := s.byPR(number); err == nil {
		return matchingArchive(archived, pr)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Record{}, err
	}
	snap, err := s.readSnapshot(number, pr.Head.OID)
	if errors.Is(err, os.ErrNotExist) {
		return Record{}, fmt.Errorf("PR %d has no saved spec snapshot for its final head %s", number, pr.Head.OID)
	}
	if err != nil {
		return Record{}, err
	}
	if snap.HeadBranch != pr.Head.Name {
		return Record{}, fmt.Errorf("saved spec snapshot branch does not match PR %d", number)
	}
	snap.MergeOID = pr.MergeOID
	snap.Markdown = snap.Spec
	if err := s.publish(snap.Record); err != nil {
		// Another invocation can publish first. The immutable winner must
		// still match the exact provider-reported merge.
		if archived, readErr := s.byPR(number); readErr == nil {
			return matchingArchive(archived, pr)
		}
		return Record{}, err
	}
	return s.byPR(number)
}

func matchingArchive(archived Record, pr pullRequest) (Record, error) {
	if archived.HeadOID != pr.Head.OID || archived.HeadBranch != pr.Head.Name || archived.MergeOID != pr.MergeOID {
		return Record{}, fmt.Errorf("archived spec for PR %d conflicts with the provider-reported merge", pr.Number)
	}
	return archived, nil
}

func digest(spec []byte) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256(spec))
}

func readSpec(path string) ([]byte, error) {
	if filepath.Base(path) != "SPEC.md" {
		return nil, errors.New("snapshot source must be a SPEC.md file")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("inspect spec snapshot source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("spec snapshot source must be a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open spec snapshot source: %w", err)
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, errors.New("spec snapshot source changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSpecSize+1))
	if err != nil {
		return nil, fmt.Errorf("read spec snapshot source: %w", err)
	}
	if after, err := file.Stat(); err != nil || after.Size() != opened.Size() || !after.ModTime().Equal(opened.ModTime()) {
		return nil, errors.New("spec snapshot source changed while reading")
	}
	if !validMarkdown(data) {
		return nil, errors.New("spec snapshot must contain nonempty UTF-8 Markdown of at most 8 MiB")
	}
	return data, nil
}

func validMarkdown(data []byte) bool {
	return len(data) <= maxSpecSize && utf8.Valid(data) && len(bytes.TrimSpace(data)) > 0
}
