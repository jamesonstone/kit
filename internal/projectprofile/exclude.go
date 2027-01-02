package projectprofile

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

const excludePattern = "/" + localRoot + "/"

func verifyUntracked(worktree string) error {
	files, err := run(worktree, "git", "ls-files", "--cached", "-z", "--", ":(top,icase)"+localRoot)
	if err != nil {
		return fmt.Errorf("verify checkout-local Kit storage: %w", err)
	}
	if len(files) > 0 {
		return fmt.Errorf("tracked files occupy %s, which blocks checkout-local storage", localRoot)
	}
	return nil
}

func (p *Profile) ensureExclude() error {
	// Linked worktrees share the main Git info/exclude file. This pattern
	// reserves only Kit's root directory and does not edit .gitignore.
	dir, err := openOwnedDir(p.commonDir, "info", true)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	if err := appendExclude(dir); err != nil {
		return fmt.Errorf("record Git's checkout-local exclusion: %w", err)
	}
	for _, root := range p.localWorktrees() {
		if err := verifyExcluded(root, localRoot+"/"); err != nil {
			return err
		}
	}
	return nil
}

func verifyExcluded(worktree, path string) error {
	if _, err := run(worktree, "git", "check-ignore", "--quiet", "--no-index", "--", path); err != nil {
		return fmt.Errorf("checkout ignore rules do not exclude %s in %s: %w", path, worktree, err)
	}
	return nil
}

func appendExclude(dir *os.Root) error {
	flags := os.O_RDWR | os.O_APPEND
	file, err := openRegular(dir, "exclude", flags)
	if errors.Is(err, fs.ErrNotExist) {
		file, err = dir.OpenFile("exclude", flags|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, fs.ErrExist) {
			file, err = openRegular(dir, "exclude", flags)
		}
	}
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if scanner.Text() == excludePattern {
			return nil
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	links, err := excludeLinkCount(file)
	if err != nil {
		return fmt.Errorf("verify Git exclude file links: %w", err)
	}
	if links != 1 {
		return errors.New("exclude file must have exactly one hard link")
	}
	_, err = io.WriteString(file, "\n"+excludePattern+"\n")
	return err
}
