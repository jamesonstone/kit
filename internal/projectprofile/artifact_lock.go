package projectprofile

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const artifactLockName = ".kit-profile-artifacts.lock"

// LockArtifacts serializes changes to shared profile artifacts. EnsureStorage
// must succeed before locking. Keep the lock file so concurrent processes
// always lock the same entry. The OS releases the lock when the process exits.
func (p *Profile) LockArtifacts(ctx context.Context) (func(), error) {
	base := p.configBase
	if p.Mode == CheckoutLocal {
		base = p.primary
	}
	return lockProfileFile(ctx, base, p.ArtifactRoot, artifactLockName)
}

// LockIssuePolicy serializes policy changes across all enrollments of the
// same repository, including checkout-local profiles with separate artifacts.
func (p *Profile) LockIssuePolicy(ctx context.Context) (func(), error) {
	return lockProfileFile(ctx, p.configBase, p.ProjectDir, ".kit-profile-issue-policy.lock")
}

func lockProfileFile(ctx context.Context, base, path, name string) (release func(), err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("lock Kit profile at %s: %w", filepath.Join(path, name), err)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return nil, err
	}
	dir, err := openOwnedDir(base, rel, false)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()

	file, err := dir.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		file, err = openRegular(dir, name, os.O_RDWR)
	}
	if err != nil {
		return nil, err
	}
	defer func() {
		if release == nil {
			_ = file.Close()
		}
	}()
	if err := waitForArtifactLock(ctx, file); err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	observed, err := dir.Lstat(name)
	if err != nil || !os.SameFile(opened, observed) {
		return nil, errors.New("lock file changed during acquisition")
	}
	return func() { _ = file.Close() }, nil
}

func waitForArtifactLock(ctx context.Context, file *os.File) error {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		locked, err := tryArtifactLock(file)
		if err != nil || locked {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
