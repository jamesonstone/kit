package agentskills

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const canonicalRoot = ".agents/skills"

func discoveryPath(value string) (string, error) {
	if !filepath.IsLocal(value) || strings.ContainsAny(value, "\\:") || strings.ContainsFunc(value, unicode.IsControl) {
		return "", errors.New("must be a repository-relative directory")
	}
	for _, part := range strings.Split(value, "/") {
		if part == ".." || strings.EqualFold(part, ".git") || (part != "." && strings.TrimRight(part, ". ") != part) {
			return "", errors.New("must stay inside the repository and outside Git metadata")
		}
	}
	path := filepath.ToSlash(filepath.Clean(value))
	if path == "." || Overlap(path, canonicalRoot) {
		return "", errors.New("cannot be the repository root or overlap the canonical skills directory")
	}
	return path, nil
}

// Overlap reports whether repository-relative slash paths name the same entry
// or one contains the other. Treat case variants as ambiguous on all platforms.
func Overlap(left, right string) bool {
	return Contains(left, right) || Contains(right, left)
}

// Contains is the directional form of Overlap.
func Contains(parent, child string) bool {
	parent, child = strings.ToLower(parent), strings.ToLower(child)
	return parent == "." || child == parent || strings.HasPrefix(child, parent+"/")
}

func overlapsAny(path string, others []string) bool {
	for _, other := range others {
		if Overlap(path, other) {
			return true
		}
	}
	return false
}

// openDirectory descends one real directory at a time. The opened directory
// must be the one observed by Lstat, even if a component changes before open.
func openDirectory(root *os.Root, path string, create bool) (*os.Root, error) {
	parent, err := root.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	if path == "." {
		return parent, nil
	}
	for _, name := range strings.Split(path, "/") {
		child, err := openChildDirectory(parent, name, create)
		_ = parent.Close()
		if err != nil {
			return nil, err
		}
		parent = child
	}
	return parent, nil
}

func openChildDirectory(parent *os.Root, name string, create bool) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if create && errors.Is(err, os.ErrNotExist) {
		if err := parent.Mkdir(name, 0755); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		info, err = parent.Lstat(name)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%q must be a real directory", name)
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := child.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		_ = child.Close()
		return nil, fmt.Errorf("directory %q changed during access", name)
	}
	return child, nil
}
