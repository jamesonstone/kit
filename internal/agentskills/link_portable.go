//go:build !windows

package agentskills

import (
	"os"
	"path"
)

func createLink(_ *os.Root, parent *os.Root, link, target string) error {
	return parent.Symlink(target, path.Base(link))
}
