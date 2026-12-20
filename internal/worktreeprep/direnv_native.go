package worktreeprep

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func (preparer *Preparer) approveDirenv(ctx context.Context, approval direnvApproval) error {
	if approval.trust == direnvSourceApproved {
		return preparer.approveDirenvFromSource(ctx, approval)
	}
	status, err := preparer.direnvStatus(ctx, approval)
	if err != nil {
		return err
	}
	switch status.allowed {
	case direnvAllowed:
		_, err := approval.validatedAllowKey()
		return err
	case direnvDenied:
		return fmt.Errorf("direnv explicitly denied %s. Only the operator can override this denial", approval.path)
	case direnvNotAllowed:
		// The native CLI both reopens the mutable loader and clears path
		// denials. Publish only the record for the bytes we have verified,
		// leaving direnv's deny-first precedence intact.
		if err := preparer.requireDirenvVersion(ctx, approval); err != nil {
			return err
		}
		key, err := approval.validatedAllowKey()
		if err != nil {
			return err
		}
		if err := publishDirenvAllow(status.configDir, approval.path, key); err != nil {
			return fmt.Errorf("approve %s with direnv: %w", approval.path, err)
		}
	default:
		return fmt.Errorf("unknown direnv approval status for %s", approval.path)
	}
	status, err = preparer.direnvStatus(ctx, approval)
	if err != nil {
		return err
	}
	if status.allowed != direnvAllowed {
		return fmt.Errorf("direnv did not approve %s", approval.path)
	}
	_, err = approval.validatedAllowKey()
	return err
}

func (preparer *Preparer) requireDirenvVersion(ctx context.Context, approval direnvApproval) error {
	version, err := preparer.run(ctx, approval.root, "direnv", "version")
	if err != nil || strings.TrimSpace(string(version)) != "2.37.1" {
		return fmt.Errorf("automatic approval for %s is unsupported with this direnv version; review the loader and use native direnv allow manually", approval.path)
	}
	return nil
}

// direnv v2.37.1 binds both record types to the lexical .envrc path and a
// newline. The allow key also includes the loader bytes; the deny key does not.
func direnvPathHash(path string) hash.Hash {
	digest := sha256.New()
	_, _ = io.WriteString(digest, path+"\n")
	return digest
}

func direnvAllowDir(configDir string) (string, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(os.Getenv("HOME"), ".local", "share")
	}
	if !filepath.IsAbs(data) || !filepath.IsAbs(configDir) {
		return "", errors.New("direnv data and config directories must be absolute")
	}
	return filepath.Join(data, "direnv", "allow"), nil
}

// publishDirenvAllow implements only the exact v2.37.1 store contract. Never
// delete denials, overwrite an existing entry, or migrate legacy stores.
func publishDirenvAllow(configDir, path, key string) error {
	dir, err := direnvAllowDir(configDir)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dir); errors.Is(err, os.ErrNotExist) {
		if _, legacyErr := os.Lstat(filepath.Join(configDir, "allow")); !errors.Is(legacyErr, os.ErrNotExist) {
			return errors.New("legacy direnv approval data requires manual review and approval")
		}
	} else if err != nil {
		return err
	}
	if err := makeTrustedDir(dir); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(dir, key), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		// A concurrent explicit approval may have recorded the same key.
		// Native status is checked again by the caller.
		return nil
	}
	if err != nil {
		return err
	}
	// direnv checks only the existence of this exact key, but native allow
	// also writes the loader path to the marker for operator inspection.
	_, err = io.WriteString(file, path+"\n")
	return errors.Join(err, file.Close())
}

func makeTrustedDir(path string) error {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		if err := makeTrustedDir(filepath.Dir(path)); err != nil {
			return err
		}
		if err := os.Mkdir(path, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	} else if err != nil {
		return err
	}
	return checkTrustedParents(path, 0)
}

type direnvStatus struct {
	allowed   int
	configDir string
}

func (preparer *Preparer) direnvStatus(ctx context.Context, approval direnvApproval) (direnvStatus, error) {
	output, err := preparer.run(ctx, approval.root, "direnv", "status", "--json")
	if err != nil {
		return direnvStatus{}, fmt.Errorf("check direnv status for %s: %w", approval.path, err)
	}
	var status struct {
		Config struct {
			Dir string `json:"ConfigDir"`
		} `json:"config"`
		State struct {
			FoundRC *struct {
				Path    string `json:"path"`
				Allowed *int   `json:"allowed"`
			} `json:"foundRC"`
		} `json:"state"`
	}
	if err := json.Unmarshal(output, &status); err != nil {
		return direnvStatus{}, fmt.Errorf("read direnv status for %s: %w", approval.path, err)
	}
	found := status.State.FoundRC
	if found == nil || found.Allowed == nil || filepath.Clean(found.Path) != approval.path {
		return direnvStatus{}, fmt.Errorf("direnv did not select the worktree loader %s", approval.path)
	}
	return direnvStatus{allowed: *found.Allowed, configDir: status.Config.Dir}, nil
}
