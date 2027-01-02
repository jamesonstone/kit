//go:build !windows && !darwin && !linux && !dragonfly && !freebsd && !netbsd && !openbsd

package projectprofile

import (
	"errors"
	"os"
)

func tryArtifactLock(_ *os.File) (bool, error) {
	return false, errors.New("Kit profile artifact locking is unsupported on this platform")
}
