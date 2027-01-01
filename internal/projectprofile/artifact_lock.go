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
func (p *Profile) LockArtifacts(ctx context.Context) (release func(), err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("lock Kit profile artifacts at %s: %w", p.ArtifactRoot, err)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	base := p.configBase
	if p.Mode == CheckoutLocal {
		base = p.primary
	}
	rel, err := filepath.Rel(base, p.ArtifactRoot)
	if err != nil {
		return nil, err
	}
	dir, err := openOwnedDir(base, rel, false)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()

	file, err := dir.OpenFile(artifactLockName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		file, err = openRegular(dir, artifactLockName, os.O_RDWR)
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
	observed, err := dir.Lstat(artifactLockName)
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
