//go:build !unix && !windows

package projectprofile

import (
	"errors"
	"os"
)

func excludeLinkCount(*os.File) (uint64, error) {
	return 0, errors.New("hard-link verification is unavailable on this platform")
}
