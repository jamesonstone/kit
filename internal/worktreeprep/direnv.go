package worktreeprep

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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
	digest string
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
		digest, enrolled := policy[resolvedPath(target.Repository)]
		if !enrolled {
			continue
		}
		approval, err := preparer.planDirenv(ctx, target, digest)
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

func readDirenvTrust(path string) (map[string]string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect direnv trust policy: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 {
		return nil, fmt.Errorf("direnv trust policy %s must be a regular file writable only by its owner", path)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read direnv trust policy: %w", err)
	}
	var policy map[string]string
	if err := json.Unmarshal(content, &policy); err != nil || policy == nil {
		return nil, fmt.Errorf("direnv trust policy %s must map absolute primary checkout paths to SHA-256 digests", path)
	}
	for root, digest := range policy {
		decoded, err := hex.DecodeString(digest)
		if !filepath.IsAbs(root) || filepath.Clean(root) != root || err != nil || len(decoded) != sha256.Size {
			return nil, fmt.Errorf("invalid primary checkout path or SHA-256 digest in direnv trust policy %s", path)
		}
		policy[root] = hex.EncodeToString(decoded)
	}
	return policy, nil
}

func (preparer *Preparer) planDirenv(ctx context.Context, target DirenvTarget, digest string) (direnvApproval, error) {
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
			source: filepath.Join(resolvedPath(location.PrimaryPath), ".envrc"), digest: digest,
		}
		return approval, approval.validate()
	}
	return direnvApproval{}, fmt.Errorf("direnv trust requires a registered worktree on a branch: %s", target.Worktree)
}

func (approval direnvApproval) validate() error {
	target, err := filepath.EvalSymlinks(approval.path)
	if err != nil {
		return fmt.Errorf("cannot inspect %s for direnv trust: %w", approval.path, err)
	}
	if target != approval.path && target != approval.source {
		return fmt.Errorf("%s must be a local file or link to the primary checkout's .envrc", approval.path)
	}
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("inspect %s: %w", approval.path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", approval.path)
	}
	file, err := os.Open(target)
	if err != nil {
		return fmt.Errorf("open %s: %w", approval.path, err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return fmt.Errorf("hash %s: %w", approval.path, err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != approval.digest {
		return fmt.Errorf("direnv checksum mismatch for %s. Review the loader before updating the local trust policy", approval.path)
	}
	return nil
}

func (preparer *Preparer) approveDirenv(ctx context.Context, approval direnvApproval) error {
	allowed, err := preparer.direnvStatus(ctx, approval)
	if err != nil {
		return err
	}
	switch allowed {
	case direnvAllowed:
		return approval.validate()
	case direnvNotAllowed:
		if err := approval.validate(); err != nil {
			return err
		}
		// Pass the directory so direnv pins the worktree path even when its
		// .envrc is a symlink to the corresponding primary checkout's file.
		if _, err := preparer.run(ctx, approval.root, "direnv", "allow", approval.root); err != nil {
			return fmt.Errorf("approve %s with direnv: %w", approval.path, err)
		}
	case direnvDenied:
		return fmt.Errorf("direnv explicitly denied %s. Only the operator can override this denial", approval.path)
	default:
		return fmt.Errorf("unknown direnv approval status for %s", approval.path)
	}
	allowed, err = preparer.direnvStatus(ctx, approval)
	if err != nil {
		return err
	}
	if allowed != direnvAllowed {
		return fmt.Errorf("direnv did not approve %s", approval.path)
	}
	return approval.validate()
}

func (preparer *Preparer) direnvStatus(ctx context.Context, approval direnvApproval) (int, error) {
	output, err := preparer.run(ctx, approval.root, "direnv", "status", "--json")
	if err != nil {
		return 0, fmt.Errorf("check direnv status for %s: %w", approval.path, err)
	}
	var status struct {
		State struct {
			FoundRC *struct {
				Path    string `json:"path"`
				Allowed *int   `json:"allowed"`
			} `json:"foundRC"`
		} `json:"state"`
	}
	if err := json.Unmarshal(output, &status); err != nil {
		return 0, fmt.Errorf("read direnv status for %s: %w", approval.path, err)
	}
	found := status.State.FoundRC
	if found == nil || found.Allowed == nil || filepath.Clean(found.Path) != approval.path {
		return 0, fmt.Errorf("direnv did not select the worktree loader %s", approval.path)
	}
	return *found.Allowed, nil
}
