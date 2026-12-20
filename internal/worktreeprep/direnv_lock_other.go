//go:build !darwin && !linux && !dragonfly && !freebsd && !netbsd && !openbsd

package worktreeprep

import (
	"context"
	"errors"
)

const direnvStoreLockSupported = false

func lockDirenvApprovalStore(_ context.Context, _ string) (func(), error) {
	return nil, errors.New("automatic source approval is unsupported on this platform; use native direnv allow")
}
