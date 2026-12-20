package worktreeprep

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// DirenvTarget identifies the intended clone and the checkout selected to run.
type DirenvTarget struct {
	Repository string
	Worktree   string
}

type direnvApproval struct {
	root   string
	path   string
	source string
	trust  string
}

// Status values reported by direnv status --json.
const (
	direnvAllowed = iota
	direnvNotAllowed
	direnvDenied
)

// PrepareDirenv validates all configured targets before granting any approvals.
// An absent policy or a repository absent from it leaves native direnv alone.
func (preparer *Preparer) PrepareDirenv(ctx context.Context, policyPath string, targets []DirenvTarget) error {
	policy, err := readDirenvTrust(policyPath)
	if err != nil {
		return err
	}
	var approvals []direnvApproval
	seen := map[string]bool{}
	for _, target := range targets {
		trust, enrolled := policy[resolvedPath(target.Repository)]
		if !enrolled {
			continue
		}
		approval, err := preparer.planDirenv(ctx, target, trust)
		if err != nil {
			return err
		}
		if !seen[approval.root] {
			approvals = append(approvals, approval)
			seen[approval.root] = true
		}
	}
	for _, approval := range approvals {
		if err := preparer.approveDirenv(ctx, approval); err != nil {
			return err
		}
	}
	return nil
}

func (preparer *Preparer) planDirenv(ctx context.Context, target DirenvTarget, trust string) (direnvApproval, error) {
	location, err := preparer.Inspect(ctx, target.Worktree)
	if err != nil {
		return direnvApproval{}, err
	}
	if !location.InsideGit || location.IsPrimary ||
		!samePath(location.PrimaryPath, target.Repository) || !samePath(location.Path, target.Worktree) {
		return direnvApproval{}, fmt.Errorf("direnv trust requires a linked worktree of %s: %s", target.Repository, target.Worktree)
	}
	entries, err := preparer.worktrees(ctx, location.Path)
	if err != nil {
		return direnvApproval{}, err
	}
	for _, entry := range entries {
		if entry.branch == "" || !samePath(entry.path, location.Path) {
			continue
		}
		root := resolvedPath(location.Path)
		approval := direnvApproval{
			root: root, path: filepath.Join(root, ".envrc"),
			source: filepath.Join(resolvedPath(location.PrimaryPath), ".envrc"), trust: trust,
		}
		if approval.trust == direnvSourceApproved {
			if !direnvStoreLockSupported {
				return direnvApproval{}, fmt.Errorf("automatic source approval is unsupported on this platform; use native direnv allow")
			}
			_, err := preparer.validatedSourceApproval(ctx, approval)
			return approval, err
		}
		_, err := approval.validatedAllowKey()
		return approval, err
	}
	return direnvApproval{}, fmt.Errorf("direnv trust requires a registered worktree on a branch: %s", target.Worktree)
}

// Compute both hashes from the same opened file. The native key must never
// be computed by reopening the mutable worktree after checking the checksum.
func (approval direnvApproval) validatedAllowKey() (string, error) {
	target, err := filepath.EvalSymlinks(approval.path)
	if err != nil {
		return "", fmt.Errorf("cannot inspect %s for direnv trust: %w", approval.path, err)
	}
	if target != approval.path && target != approval.source {
		return "", fmt.Errorf("%s must be a local file or link to the primary checkout's .envrc", approval.path)
	}
	file, err := openDirenvLoader(target)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash, native := sha256.New(), direnvPathHash(approval.path)
	if _, err := io.Copy(io.MultiWriter(hash, native), file); err != nil {
		return "", fmt.Errorf("hash %s: %w", approval.path, err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != approval.trust {
		return "", fmt.Errorf("direnv checksum mismatch for %s. Review the loader before updating the local trust policy", approval.path)
	}
	return hex.EncodeToString(native.Sum(nil)), nil
}

// Never open a final symlink, FIFO, or other non-regular file as loader data.
func openDirenvLoader(target string) (*os.File, error) {
	info, err := os.Lstat(target)
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", target, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", target)
	}
	file, err := openRegularDirenvFile(target)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", target, err)
	}
	opened, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("inspect opened loader %s: %w", target, err)
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		_ = file.Close()
		return nil, fmt.Errorf("loader %s changed while opening it", target)
	}
	return file, nil
}
