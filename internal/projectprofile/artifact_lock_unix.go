//go:build darwin || linux || dragonfly || freebsd || netbsd || openbsd

package projectprofile

import (
	"errors"
	"os"
	"syscall"
)

func tryArtifactLock(file *os.File) (bool, error) {
	err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, syscall.EWOULDBLOCK), errors.Is(err, syscall.EAGAIN), errors.Is(err, syscall.EINTR):
		return false, nil
	default:
		return false, err
	}
}
