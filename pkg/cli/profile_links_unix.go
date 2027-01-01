//go:build unix

package cli

import (
	"fmt"
	"os"
	"syscall"
)

func verifyProfileFileLinks(path string, info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 1 {
		return fmt.Errorf("profile artifact may not be hard-linked: %s", path)
	}
	return nil
}
