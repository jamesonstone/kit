package specarchive

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	pendingArea = "pending"
	mergedArea  = "merged"
	metadata    = "record.json"
	specFile    = "SPEC.md"
)

func prKey(number int) string {
	return "pr-" + strconv.Itoa(number)
}

func snapshotKey(number int, head string) string {
	return prKey(number) + "-" + head + ".json"
}

func (s *Store) writeSnapshot(snap pending) error {
	if _, err := s.byPR(snap.PR); err == nil {
		return fmt.Errorf("PR %d already has an immutable archive", snap.PR)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	area, err := s.openArea(pendingArea, true)
	if err != nil {
		return err
	}
	defer closeRoot(area)
	key := snapshotKey(snap.PR, snap.HeadOID)
	if old, err := s.loadSnapshot(area, snap.PR, snap.HeadOID); err == nil {
		if old.Digest == snap.Digest && old.HeadBranch == snap.HeadBranch && old.Repository == snap.Repository {
			return nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	temp := ".snapshot-" + rand.Text()
	if err := area.Mkdir(temp, 0700); err != nil {
		return err
	}
	defer func() { _ = area.RemoveAll(temp) }()
	dir, err := openDirectory(area, temp, false)
	if err != nil {
		return err
	}
	err = writeNew(dir, metadata, data)
	closeRoot(dir)
	if err != nil {
		return fmt.Errorf("write spec snapshot for PR %d: %w", snap.PR, err)
	}
	return area.Rename(filepath.Join(temp, metadata), key)
}

func (s *Store) readSnapshot(number int, head string) (pending, error) {
	area, err := s.openArea(pendingArea, false)
	if err != nil {
		return pending{}, err
	}
	defer closeRoot(area)
	return s.loadSnapshot(area, number, head)
}

func (s *Store) loadSnapshot(area *os.Root, number int, head string) (pending, error) {
	data, err := readRegular(area, snapshotKey(number, head), 2*maxSpecSize)
	if err != nil {
		return pending{}, err
	}
	var snap pending
	if err := json.Unmarshal(data, &snap); err != nil {
		return pending{}, fmt.Errorf("read saved spec snapshot for PR %d: %w", number, err)
	}
	if !s.validRecord(snap.Record, number) || snap.HeadOID != head || snap.MergeOID != "" ||
		!validMarkdown(snap.Spec) || digest(snap.Spec) != snap.Digest {
		return pending{}, fmt.Errorf("invalid saved spec snapshot for PR %d", number)
	}
	return snap, nil
}

// publish builds a complete private directory before renaming it into place,
// so fresh readers only see the Markdown together with its provenance.
func (s *Store) publish(record Record) error {
	area, err := s.openArea(mergedArea, true)
	if err != nil {
		return err
	}
	defer closeRoot(area)
	temp := ".archive-" + rand.Text()
	if err := area.Mkdir(temp, 0700); err != nil {
		return err
	}
	defer func() { _ = area.RemoveAll(temp) }()
	dir, err := openDirectory(area, temp, false)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err == nil {
		err = writeNew(dir, metadata, append(data, '\n'))
	}
	if err == nil {
		err = writeNew(dir, specFile, record.Markdown)
	}
	closeRoot(dir)
	if err != nil {
		return fmt.Errorf("prepare archive for PR %d: %w", record.PR, err)
	}
	key := prKey(record.PR)
	if _, err := area.Lstat(key); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return err
		}
		return fmt.Errorf("archive destination for PR %d is occupied", record.PR)
	}
	if err := area.Rename(temp, key); err != nil {
		return fmt.Errorf("publish archive for PR %d: %w", record.PR, err)
	}
	return nil
}

func (s *Store) validRecord(r Record, number int) bool {
	return r.PR == number && r.RepoID == s.repoID && repositoryName.MatchString(r.Repository) &&
		r.HeadBranch != "" && fullOID.MatchString(r.HeadOID)
}

func (s *Store) byPR(number int) (Record, error) {
	area, err := s.openArea(mergedArea, false)
	if err != nil {
		return Record{}, err
	}
	defer closeRoot(area)
	return s.readArchived(area, number)
}

func (s *Store) readArchived(area *os.Root, number int) (Record, error) {
	dir, err := openDirectory(area, prKey(number), false)
	if err != nil {
		return Record{}, err
	}
	defer closeRoot(dir)
	r, err := s.readArchiveMetadata(dir, number)
	if err != nil {
		return Record{}, err
	}
	r.Markdown, err = readRegular(dir, specFile, maxSpecSize)
	if err != nil || !validMarkdown(r.Markdown) || digest(r.Markdown) != r.Digest {
		return Record{}, fmt.Errorf("missing or invalid archived Markdown for PR %d", number)
	}
	r.Path = filepath.Join(s.projectDir, archiveDir, mergedArea, prKey(number), specFile)
	return r, nil
}

func (s *Store) readArchiveMetadata(dir *os.Root, number int) (Record, error) {
	data, err := readRegular(dir, metadata, 64*1024)
	if err != nil {
		// A directory with missing contents is an invalid archive, not a free destination.
		return Record{}, fmt.Errorf("read archive metadata for PR %d: %v", number, err)
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return Record{}, fmt.Errorf("read archive metadata for PR %d: %w", number, err)
	}
	if !s.validRecord(r, number) || !fullOID.MatchString(r.MergeOID) {
		return Record{}, fmt.Errorf("invalid archive metadata for PR %d", number)
	}
	return r, nil
}

// Lookup reads exact archived Markdown by positive PR number or full merge SHA.
// It works without a network request or the original worktree.
func (s *Store) Lookup(ref string) (Record, error) {
	if number, err := strconv.Atoi(ref); err == nil && number > 0 && strconv.Itoa(number) == ref {
		r, err := s.byPR(number)
		if errors.Is(err, os.ErrNotExist) {
			err = fmt.Errorf("no archived spec for PR %d: %w", number, err)
		}
		return r, err
	}
	if !fullOID.MatchString(ref) {
		return Record{}, errors.New("archive lookup requires a positive PR number or full merge commit SHA")
	}
	area, err := s.openArea(mergedArea, false)
	if err != nil {
		return Record{}, fmt.Errorf("look up archived merge %s: %w", ref, err)
	}
	defer closeRoot(area)
	file, err := area.Open(".")
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = file.Close() }()
	entries, err := file.ReadDir(-1)
	if err != nil {
		return Record{}, err
	}
	var match int
	for _, entry := range entries {
		digits, ok := strings.CutPrefix(entry.Name(), "pr-")
		number, err := strconv.Atoi(digits)
		if !ok || err != nil || number < 1 || prKey(number) != entry.Name() {
			continue
		}
		dir, err := openDirectory(area, entry.Name(), false)
		if err != nil {
			return Record{}, err
		}
		r, err := s.readArchiveMetadata(dir, number)
		closeRoot(dir)
		if err != nil {
			return Record{}, err
		}
		if r.MergeOID == ref {
			if match != 0 {
				return Record{}, fmt.Errorf("merge commit %s belongs to multiple archived PRs; look up by PR number", ref)
			}
			match = number
		}
	}
	if match == 0 {
		return Record{}, fmt.Errorf("no archived spec for merge commit %s: %w", ref, os.ErrNotExist)
	}
	return s.readArchived(area, match)
}
