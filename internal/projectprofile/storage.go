package projectprofile

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const bindingRoot = "kit/project-bindings"
const bindingLimit = 16 * 1024

type binding struct {
	Version int        `json:"version"`
	Mode    Mode       `json:"mode"`
	Origin  string     `json:"origin"`
	Repo    repository `json:"repository"`
}

func (b binding) compatible(other binding) error {
	if b.Repo.ID != other.Repo.ID {
		return errors.New("this clone already belongs to a different Kit project")
	}
	if b.Mode != other.Mode {
		return fmt.Errorf("this clone is already enrolled in %s mode", b.Mode)
	}
	return nil
}

func userConfigBase() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return physicalPath(filepath.Clean(base))
}

// Resolve aliases in the user-selected configuration base, including when
// some of its directories have not yet been created. Kit-owned paths below
// that base are instead traversed without symbolic links.
func physicalPath(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	parent := filepath.Dir(path)
	if !errors.Is(err, fs.ErrNotExist) || parent == path {
		return resolved, err
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("configuration path %s does not resolve to a directory", path)
	}
	resolved, err = physicalPath(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, filepath.Base(path)), nil
}

func bindingName(commonDir string) string {
	return digest(commonDir) + ".json"
}

func readBinding(base, commonDir string) (binding, error) {
	dir, err := openOwnedDir(base, bindingRoot, false)
	if err != nil {
		return binding{}, err
	}
	defer func() { _ = dir.Close() }()
	return bindingAt(dir, bindingName(commonDir))
}

func bindingAt(dir *os.Root, name string) (binding, error) {
	file, err := openRegular(dir, name, os.O_RDONLY)
	if err != nil {
		return binding{}, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, bindingLimit+1))
	if err != nil {
		return binding{}, err
	}
	var result binding
	err = json.Unmarshal(data, &result)
	if len(data) > bindingLimit || err != nil || result.Version != 1 ||
		(result.Mode != CheckoutLocal && result.Mode != External) ||
		result.Repo.ID <= 0 || !validRepositoryName(result.Repo.Name) || !validRepositoryName(result.Origin) {
		return binding{}, errors.New("invalid Kit project registration")
	}
	return result, nil
}

func writeBinding(base, commonDir string, value binding) error {
	dir, err := openOwnedDir(base, bindingRoot, true)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	name := bindingName(commonDir)
	previous, err := bindingAt(dir, name)
	if err == nil {
		if err := previous.compatible(value); err != nil || previous == value {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	exists := err == nil

	tmp := ".register-" + rand.Text()
	file, err := dir.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Remove(tmp) }()
	encodeErr := json.NewEncoder(file).Encode(value)
	if err := errors.Join(encodeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	if exists {
		return dir.Rename(tmp, name)
	}
	if err := dir.Link(tmp, name); !errors.Is(err, fs.ErrExist) {
		return err
	}
	// A concurrent enrollment created the binding. Respect its project and
	// mode, and let a subsequent invocation refresh a changed origin.
	winner, err := bindingAt(dir, name)
	if err != nil {
		return err
	}
	return winner.compatible(value)
}

// openOwnedDir opens only real directories beneath the provided trust root.
func openOwnedDir(base, rel string, create bool) (*os.Root, error) {
	if !filepath.IsLocal(rel) {
		return nil, errors.New("storage path escapes the Kit root")
	}
	curr, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	if rel == "." {
		return curr, nil
	}
	for _, component := range strings.Split(filepath.ToSlash(filepath.Clean(rel)), "/") {
		next, err := openChildDir(curr, component, create)
		_ = curr.Close()
		if err != nil {
			return nil, err
		}
		curr = next
	}
	return curr, nil
}

func openChildDir(parent *os.Root, name string, create bool) (*os.Root, error) {
	observed, err := parent.Lstat(name)
	if create && errors.Is(err, fs.ErrNotExist) {
		if err := parent.Mkdir(name, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		observed, err = parent.Lstat(name)
	}
	if err != nil {
		return nil, err
	}
	if !observed.IsDir() || observed.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s must be a real directory", filepath.Join(parent.Name(), name))
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := child.Stat(".")
	if err != nil || !os.SameFile(observed, opened) {
		_ = child.Close()
		return nil, fmt.Errorf("directory %q changed while opening Kit storage", name)
	}
	return child, nil
}

func openRegular(root *os.Root, name string, flags int) (*os.File, error) {
	observed, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !observed.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", filepath.Join(root.Name(), name))
	}
	file, err := root.OpenFile(name, flags, 0)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err != nil || !os.SameFile(observed, opened) {
		_ = file.Close()
		return nil, fmt.Errorf("file %q changed while opening it", name)
	}
	return file, nil
}
