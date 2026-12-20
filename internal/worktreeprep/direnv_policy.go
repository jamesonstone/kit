package worktreeprep

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const direnvSourceApproved = "source-approved"

func readDirenvTrust(path string) (map[string]string, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("direnv trust policy path must be absolute: %s", path)
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect direnv trust policy: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 || !ownedByOperator(info) {
		return nil, fmt.Errorf("direnv trust policy %s must be a regular file writable only by its owner", path)
	}
	if err := checkTrustedParents(filepath.Dir(path), 0); err != nil {
		return nil, fmt.Errorf("inspect direnv trust policy directory: %w", err)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open direnv trust policy: %w", err)
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("inspect opened direnv trust policy: %w", err)
	}
	if !os.SameFile(info, opened) || opened.Mode().Perm()&0o022 != 0 || !ownedByOperator(opened) {
		return nil, fmt.Errorf("direnv trust policy %s changed while opening it", path)
	}
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read direnv trust policy: %w", err)
	}
	var policy map[string]string
	if err := json.Unmarshal(content, &policy); err != nil || policy == nil {
		return nil, fmt.Errorf("direnv trust policy %s must map absolute primary checkout paths to SHA-256 digests or source-approved", path)
	}
	for root, trust := range policy {
		if !filepath.IsAbs(root) || filepath.Clean(root) != root {
			return nil, fmt.Errorf("invalid primary checkout path in direnv trust policy %s", path)
		}
		if trust == direnvSourceApproved {
			continue
		}
		decoded, err := hex.DecodeString(trust)
		if err != nil || len(decoded) != sha256.Size {
			return nil, fmt.Errorf("invalid SHA-256 digest or trust mode in direnv trust policy %s", path)
		}
		policy[root] = hex.EncodeToString(decoded)
	}
	return policy, nil
}

// Check the lexical path before following any symlinks. A root- or operator-
// owned sticky directory is safe because an untrusted user cannot replace a
// child otherwise accepted by this check.
func checkTrustedParents(path string, links int) error {
	if links > 40 {
		return fmt.Errorf("too many symlinks in %s", path)
	}
	parent := filepath.Dir(path)
	if parent != path {
		if err := checkTrustedParents(parent, links); err != nil {
			return err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !ownedByOperator(info) && !ownedByRoot(info) {
		return fmt.Errorf("%s is not owned by the operator or root", path)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return err
		}
		if filepath.Clean(target) != target {
			return fmt.Errorf("%s has a non-canonical directory symlink target", path)
		}
		if !filepath.IsAbs(target) {
			physicalParent, err := filepath.EvalSymlinks(parent)
			if err != nil {
				return err
			}
			target = filepath.Join(physicalParent, target)
		}
		return checkTrustedParents(target, links+1)
	}
	if !info.IsDir() || (info.Mode().Perm()&0o022 != 0 && info.Mode()&os.ModeSticky == 0) {
		return fmt.Errorf("%s is not a trusted directory", path)
	}
	return nil
}
