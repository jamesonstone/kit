package projectprofile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const ownerFile = ".kit-project"

func (p *Profile) VerifyStorage() error {
	if err := p.verifyProjectLocation(); err != nil {
		return err
	}
	if err := inspectArtifactDir(p.configBase, p.ProjectDir); err != nil {
		return err
	}
	if p.Mode == External {
		return errors.Join(inspectArtifactDir(p.configBase, p.ArtifactRoot), inspectArtifactDir(p.configBase, p.WorkingRoot))
	}
	for _, root := range p.localWorktrees() {
		if err := p.verifyLocalRoot(root); err != nil {
			return err
		}
	}
	return errors.Join(inspectArtifactDir(p.primary, p.ArtifactRoot), inspectArtifactDir(p.SourceRoot, p.WorkingRoot))
}

func (p *Profile) verifyProjectLocation() error {
	worktrees, err := inspectWorktrees(p.SourceRoot)
	if err != nil {
		return err
	}
	bindings := filepath.Join(p.configBase, bindingRoot)
	for _, tree := range worktrees {
		if withinPath(tree.path, filepath.Join(p.configBase, "kit")) ||
			withinPath(tree.path, p.ProjectDir) || withinPath(tree.path, bindings) {
			return fmt.Errorf("configuration and archive storage must be outside Git worktree %s", tree.path)
		}
		if p.Mode == External && (withinPath(p.ArtifactRoot, tree.path) || withinPath(p.WorkingRoot, tree.path)) {
			return fmt.Errorf("external Kit storage overlaps Git worktree %s", tree.path)
		}
	}
	if p.Mode == CheckoutLocal && (p.primary != worktrees[0].path || worktrees[0].bare) {
		return errors.New("primary Git worktree changed while resolving checkout-local storage")
	}
	return nil
}

func (p *Profile) localWorktrees() []string {
	if p.primary == p.SourceRoot {
		return []string{p.primary}
	}
	return []string{p.primary, p.SourceRoot}
}

func (p *Profile) verifyLocalRoot(root string) error {
	if err := verifyUntracked(root); err != nil {
		return err
	}
	dir, err := openOwnedDir(root, localRoot, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	if err := p.checkOwnership(dir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return verifyExcluded(root, localRoot+"/")
}

func (p *Profile) EnsureStorage() error {
	if err := p.VerifyStorage(); err != nil {
		return err
	}
	if err := os.MkdirAll(p.configBase, 0700); err != nil {
		return err
	}
	if err := createArtifactDir(p.configBase, p.ProjectDir); err != nil {
		return err
	}
	if p.Mode == External {
		if err := createArtifactDir(p.configBase, p.ArtifactRoot); err != nil {
			return err
		}
		return createArtifactDir(p.configBase, p.WorkingRoot)
	}
	if err := p.ensureExclude(); err != nil {
		return err
	}
	for _, root := range p.localWorktrees() {
		if err := p.ensureLocalRoot(root); err != nil {
			return err
		}
	}
	if err := createArtifactDir(p.primary, p.ArtifactRoot); err != nil {
		return err
	}
	return createArtifactDir(p.SourceRoot, p.WorkingRoot)
}

func (p *Profile) ensureLocalRoot(root string) error {
	dir, err := openOwnedDir(root, localRoot, true)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	return p.claimOwnership(dir)
}

func (p *Profile) checkOwnership(dir *os.Root) error {
	file, err := openRegular(dir, ownerFile, os.O_RDONLY)
	if errors.Is(err, fs.ErrNotExist) {
		entries, listErr := fs.ReadDir(dir.FS(), ".")
		if listErr != nil {
			return listErr
		}
		if len(entries) != 0 {
			return fmt.Errorf("%s is occupied by files outside this Kit profile", dir.Name())
		}
	}
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	value, err := io.ReadAll(io.LimitReader(file, 256))
	if err != nil {
		return err
	}
	if string(value) != p.ProjectID+"\n" {
		return fmt.Errorf("%s belongs to a different Kit project", dir.Name())
	}
	return nil
}

func (p *Profile) claimOwnership(dir *os.Root) error {
	if err := p.checkOwnership(dir); !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	file, err := dir.OpenFile(ownerFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		return p.checkOwnership(dir)
	}
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(file, p.ProjectID+"\n")
	return errors.Join(writeErr, file.Close())
}

func inspectArtifactDir(base, destination string) error {
	rel, err := filepath.Rel(base, destination)
	if err != nil {
		return err
	}
	dir, err := openOwnedDir(base, rel, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return dir.Close()
}

func createArtifactDir(base, destination string) error {
	rel, err := filepath.Rel(base, destination)
	if err != nil {
		return err
	}
	dir, err := openOwnedDir(base, rel, true)
	if err != nil {
		return err
	}
	return dir.Close()
}
