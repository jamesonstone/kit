//go:build !unix

package worktreeprep

import "os"

// Do not use checksum enrollment on platforms where we cannot establish the
// owner or interpret directory permissions. Native manual approval still works.
func ownedByOperator(os.FileInfo) bool { return false }
func ownedByRoot(os.FileInfo) bool     { return false }

func openRegularDirenvFile(path string) (*os.File, error) { return os.Open(path) }
