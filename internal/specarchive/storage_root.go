package specarchive

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// openArea pins the store directories without following links between them.
func (s *Store) openArea(name string, create bool) (*os.Root, error) {
	info, err := os.Lstat(s.projectDir)
	if err != nil {
		return nil, fmt.Errorf("inspect Kit project directory: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("project archive root must be a real directory")
	}
	project, err := os.OpenRoot(s.projectDir)
	if err != nil {
		return nil, err
	}
	defer closeRoot(project)
	if opened, err := project.Stat("."); err != nil || !os.SameFile(info, opened) {
		return nil, errors.New("project archive root changed while opening")
	}
	archive, err := openDirectory(project, archiveDir, create)
	if err != nil {
		return nil, err
	}
	defer closeRoot(archive)
	return openDirectory(archive, name, create)
}

func openDirectory(parent *os.Root, name string, create bool) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if create && errors.Is(err, os.ErrNotExist) {
		if err := parent.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		info, err = parent.Lstat(name)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("archive location %q must be a real directory", name)
	}
	root, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		closeRoot(root)
		return nil, fmt.Errorf("archive directory %q changed while opening", name)
	}
	return root, nil
}

func closeRoot(root *os.Root) {
	_ = root.Close()
}

func readRegular(root *os.Root, name string, limit int64) ([]byte, error) {
	if filepath.Base(name) != name {
		return nil, errors.New("archive file must be a direct child of its directory")
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("archive file %q must be regular", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("archive file %q changed while opening", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("archive file %q exceeds its size limit", name)
	}
	return data, err
}

func writeNew(root *os.Root, name string, bytes []byte) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(bytes)
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}
