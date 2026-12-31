package agentskills

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
)

// Creation is a create-only guide or relative directory link.
type Creation struct {
	projectRoot string
	Path        string
	Content     string
	Target      string
}

func (c Creation) Apply() (resultErr error) {
	defer func() {
		if resultErr != nil {
			resultErr = fmt.Errorf("create %s: %w", c.Path, resultErr)
		}
	}()
	root, err := os.OpenRoot(c.projectRoot)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	name := path.Base(c.Path)
	if c.Target != "" {
		skills, err := openDirectory(root, canonicalRoot, false)
		if err != nil {
			return err
		}
		issues, _ := inspectBundle(skills, name)
		_ = skills.Close()
		if len(issues) > 0 {
			return fmt.Errorf("canonical bundle is no longer valid: %s", issues[0])
		}
	}

	parent, err := openDirectory(root, path.Dir(c.Path), true)
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()

	if c.Target != "" {
		return createLink(root, parent, c.Path, c.Target)
	}
	file, err := parent.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(file, c.Content)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("check the new guide for an incomplete write: %w", err)
	}
	return nil
}
