package agentskills

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

// Windows needs a repository-rooted Symlink call to recognize a target in
// another directory as a directory link. Pin each destination ancestor
// against replacement while that call resolves the repository-relative path.
func createLink(root, parent *os.Root, link, target string) error {
	dir := path.Dir(link)
	lockedPath, err := filepath.EvalSymlinks(root.Name())
	if err != nil {
		return err
	}
	for _, part := range strings.Split(dir, "/") {
		lockedPath = filepath.Join(lockedPath, part)
		name, err := syscall.UTF16PtrFromString(lockedPath)
		if err != nil {
			return err
		}
		handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil,
			syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
		if err != nil {
			return fmt.Errorf("pin discovery directory %q: %w", part, err)
		}
		defer func() { _ = syscall.CloseHandle(handle) }()
		var info syscall.ByHandleFileInformation
		if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
			return err
		}
		if info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
			info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 {
			return fmt.Errorf("%q must be a real directory", part)
		}
	}
	expected, err := parent.Stat(".")
	if err != nil {
		return err
	}
	current, err := root.Lstat(filepath.FromSlash(dir))
	if err != nil || !os.SameFile(expected, current) {
		return errors.New("discovery directory changed before link creation")
	}
	return root.Symlink(filepath.FromSlash(target), filepath.FromSlash(link))
}
