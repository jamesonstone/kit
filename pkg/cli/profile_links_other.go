//go:build !unix && !windows

package cli

import (
	"fmt"
	"os"
)

func verifyProfileFileLinks(path string, _ os.FileInfo) error {
	return fmt.Errorf("cannot verify profile artifact link ownership on this platform: %s", path)
}
