//go:build darwin || linux || dragonfly || freebsd || netbsd || openbsd

package worktreeprep

import (
	"context"
	"errors"
	"path/filepath"
	"syscall"
	"time"
)

const direnvStoreLockSupported = true

// Lock the existing directory rather than a marker that could be unlinked.
// Closing the descriptor releases it even if the process exits unexpectedly.
func lockDirenvApprovalStore(ctx context.Context, dir string) (func(), error) {
	if err := checkTrustedParents(dir, 0); err != nil {
		return nil, err
	}
	physical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	if err := checkTrustedParents(physical, 0); err != nil {
		return nil, err
	}
	fd, err := syscall.Open(physical, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	release := func() { _ = syscall.Close(fd) }
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			release()
			return nil, err
		}
		err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return release, nil
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			release()
			return nil, err
		}
		select {
		case <-ctx.Done():
			release()
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}
