// Package projectprofile resolves explicitly enrolled, uncommitted Kit projects.
package projectprofile

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Mode string

const (
	CheckoutLocal Mode = "checkout-local"
	External      Mode = "external"

	localRoot = ".kit-local"
)

type Profile struct {
	Mode         Mode
	ProjectID    string
	Repo         string
	SourceRoot   string
	ArtifactRoot string
	WorkingRoot  string
	ProjectDir   string
	LaneID       string

	commonDir  string
	configBase string
	primary    string
}

// Resolve discovers a profile enrolled for the current clone. The Git common
// directory is shared by linked worktrees. A separate clone opts in explicitly.
// Ordinary repositories need no authentication or GitHub lookup.
func Resolve(cwd string) (*Profile, error) {
	return resolve(cwd, githubRepository)
}

func resolve(cwd string, verify verifyRepository) (*Profile, error) {
	base, err := userConfigBase()
	if err != nil {
		// With no user configuration location there is no enrolled clone.
		return nil, nil
	}
	if _, err := os.Lstat(filepath.Join(base, bindingRoot)); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	checkout, err := inspectCheckout(cwd)
	if err != nil {
		return nil, nil
	}
	saved, err := readBinding(base, checkout.common)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("read Kit project registration: %w", err)
	}

	if err := checkout.readOrigin(); err != nil {
		return nil, err
	}
	repo := saved.Repo
	if !strings.EqualFold(saved.Origin, checkout.origin) {
		repo, err = verify(checkout.root, checkout.origin)
		if err != nil {
			return nil, fmt.Errorf("reverify changed origin: %w", err)
		}
		if repo.ID != saved.Repo.ID {
			return nil, errors.New("origin changed to a different GitHub repository than the enrolled project")
		}
	}
	profile, err := newProfile(base, checkout, repo, saved.Mode)
	if err != nil {
		return nil, err
	}
	if err := profile.VerifyStorage(); err != nil {
		return nil, err
	}
	return profile, nil
}

// Enroll verifies the repository's stable GitHub identity and records the
// requested mode. Calling it again with the same mode re-verifies origin.
func Enroll(cwd string, mode Mode) (*Profile, error) {
	return enroll(cwd, mode, githubRepository)
}

func enroll(cwd string, mode Mode, verify verifyRepository) (*Profile, error) {
	if mode != CheckoutLocal && mode != External {
		return nil, fmt.Errorf("unsupported Kit project storage mode %q", mode)
	}
	checkout, err := inspectCheckout(cwd)
	if err != nil {
		return nil, fmt.Errorf("inspect Git checkout: %w", err)
	}
	if err := checkout.readOrigin(); err != nil {
		return nil, err
	}
	base, err := userConfigBase()
	if err != nil {
		return nil, err
	}
	repo, err := verify(checkout.root, checkout.origin)
	if err != nil {
		return nil, err
	}

	profile, err := newProfile(base, checkout, repo, mode)
	if err != nil {
		return nil, err
	}
	saved := binding{Version: 1, Mode: mode, Origin: checkout.origin, Repo: repo}
	if current, err := readBinding(base, checkout.common); err == nil {
		if err := current.compatible(saved); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read Kit project registration: %w", err)
	}
	if err := profile.EnsureStorage(); err != nil {
		return nil, err
	}
	if err := writeBinding(base, checkout.common, saved); err != nil {
		return nil, fmt.Errorf("save Kit project registration: %w", err)
	}
	return profile, nil
}

func newProfile(base string, checkout checkout, repo repository, mode Mode) (*Profile, error) {
	if repo.ID <= 0 || !validRepositoryName(repo.Name) {
		return nil, errors.New("invalid GitHub project identity")
	}
	worktrees, err := inspectWorktrees(checkout.root)
	if err != nil {
		return nil, err
	}
	laneRef, err := checkout.laneRef()
	if err != nil {
		return nil, err
	}
	id := strconv.FormatInt(repo.ID, 10)
	projectDir := filepath.Join(base, "kit", "projects", githubHost, id)
	laneID := digest(checkout.worktree + "\x00" + laneRef)
	artifactRoot, laneRoot := filepath.Join(projectDir, "profile"), projectDir
	if mode == CheckoutLocal {
		if worktrees[0].bare {
			return nil, errors.New("checkout-local storage needs a primary Git worktree")
		}
		artifactRoot = filepath.Join(worktrees[0].path, localRoot, "project")
		laneRoot = filepath.Join(checkout.root, localRoot)
	}
	return &Profile{
		Mode: mode, ProjectID: githubHost + "/" + id, Repo: repo.Name,
		SourceRoot: checkout.root, ArtifactRoot: artifactRoot,
		WorkingRoot: filepath.Join(laneRoot, "lanes", laneID), ProjectDir: projectDir,
		LaneID: laneID, configBase: base, commonDir: checkout.common, primary: worktrees[0].path,
	}, nil
}

// withinPath treats case variants conservatively because they may resolve to
// the same entry on the user's filesystem.
func withinPath(root, path string) bool {
	relative, err := filepath.Rel(strings.ToLower(root), strings.ToLower(path))
	return err == nil && filepath.IsLocal(relative)
}

func digest(s string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))
}
