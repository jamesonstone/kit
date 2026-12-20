package worktreeprep

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type direnvSourceApproval struct {
	configDir    string
	targetKey    string
	targetStatus int
}

func (preparer *Preparer) validatedSourceApproval(ctx context.Context, approval direnvApproval) (direnvSourceApproval, error) {
	if err := approval.requireDirectSourceLink(); err != nil {
		return direnvSourceApproval{}, err
	}
	sourceKey, targetKey, err := approval.direnvSourceKeys()
	if err != nil {
		return direnvSourceApproval{}, err
	}
	if err := preparer.requireDirenvVersion(ctx, approval); err != nil {
		return direnvSourceApproval{}, err
	}
	status, err := preparer.direnvStatus(ctx, approval)
	if err != nil {
		return direnvSourceApproval{}, err
	}
	switch status.allowed {
	case direnvDenied:
		return direnvSourceApproval{}, fmt.Errorf("direnv explicitly denied %s. Only the operator can override this denial", approval.path)
	case direnvAllowed, direnvNotAllowed:
	default:
		return direnvSourceApproval{}, fmt.Errorf("unknown direnv approval status for %s", approval.path)
	}
	dir, err := direnvAllowDir(status.configDir)
	if err != nil {
		return direnvSourceApproval{}, err
	}
	for _, path := range []string{approval.source, approval.path} {
		if err := checkDirenvDeny(dir, path); err != nil {
			return direnvSourceApproval{}, err
		}
	}
	if err := checkExplicitSourceAllow(dir, approval.source, sourceKey); err != nil {
		return direnvSourceApproval{}, err
	}
	// Recheck the same bytes and direct link after the external status call
	// and approval-store reads. This does not lock the files against changes.
	currentSourceKey, currentTargetKey, err := approval.direnvSourceKeys()
	if err != nil {
		return direnvSourceApproval{}, fmt.Errorf("recheck the primary loader before direnv approval: %w; review it and retry", err)
	}
	if currentSourceKey != sourceKey || currentTargetKey != targetKey {
		return direnvSourceApproval{}, fmt.Errorf("primary loader %s changed during direnv validation; review it and retry", approval.source)
	}
	if err := approval.requireDirectSourceLink(); err != nil {
		return direnvSourceApproval{}, err
	}
	return direnvSourceApproval{configDir: status.configDir, targetKey: targetKey, targetStatus: status.allowed}, nil
}

// Require a direct link to the literal loader, not a same-content local
// file or a link through some other path.
func (approval direnvApproval) requireDirectSourceLink() error {
	link, err := os.Readlink(approval.path)
	relative, relErr := filepath.Rel(approval.root, approval.source)
	if err != nil || (link != approval.source && (relErr != nil || link != relative)) {
		return fmt.Errorf("source-approved mode requires %s to be a direct symlink to %s", approval.path, approval.source)
	}
	return nil
}

func (approval direnvApproval) direnvSourceKeys() (string, string, error) {
	file, err := openDirenvLoader(approval.source)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = file.Close() }()
	source, target := direnvPathHash(approval.source), direnvPathHash(approval.path)
	if _, err := io.Copy(io.MultiWriter(source, target), file); err != nil {
		return "", "", fmt.Errorf("hash %s: %w", approval.source, err)
	}
	return hex.EncodeToString(source.Sum(nil)), hex.EncodeToString(target.Sum(nil)), nil
}

func checkDirenvDeny(allowDir, path string) error {
	deny := filepath.Join(filepath.Dir(allowDir), "deny", hex.EncodeToString(direnvPathHash(path).Sum(nil)))
	if _, err := os.Lstat(deny); err == nil {
		return fmt.Errorf("direnv explicitly denied %s. Only the operator can override this denial", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect direnv denial for %s: %w", path, err)
	}
	return nil
}

func checkExplicitSourceAllow(dir, path, key string) error {
	missingApproval := fmt.Errorf("no explicit direnv approval for the current primary loader %s; review it and run native direnv allow on its checkout directory", path)
	if err := checkTrustedParents(dir, 0); errors.Is(err, os.ErrNotExist) {
		return missingApproval
	} else if err != nil {
		return fmt.Errorf("inspect direnv approval store: %w", err)
	}
	marker := filepath.Join(dir, key)
	info, err := os.Lstat(marker)
	if errors.Is(err, os.ErrNotExist) {
		return missingApproval
	}
	if err != nil {
		return fmt.Errorf("inspect explicit direnv approval for %s: %w", path, err)
	}
	if !info.Mode().IsRegular() || !ownedByOperator(info) || info.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("explicit direnv approval for %s is not a protected operator-owned record", path)
	}
	file, err := openRegularDirenvFile(marker)
	if err != nil {
		return fmt.Errorf("open explicit direnv approval for %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil {
		return fmt.Errorf("inspect opened direnv approval for %s: %w", path, err)
	}
	if !os.SameFile(info, opened) || !ownedByOperator(opened) || opened.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("explicit direnv approval for %s changed while opening it", path)
	}
	// Require a native path record, not a mere whitelist or an arbitrary file.
	expected := path + "\n"
	content, err := io.ReadAll(io.LimitReader(file, int64(len(expected)+1)))
	if err != nil {
		return fmt.Errorf("read explicit direnv approval for %s: %w", path, err)
	}
	if string(content) != expected {
		return fmt.Errorf("explicit direnv approval for %s is not a native path record", path)
	}
	return nil
}

func (preparer *Preparer) approveDirenvFromSource(ctx context.Context, approval direnvApproval) error {
	record, err := preparer.validatedSourceApproval(ctx, approval)
	if err != nil {
		return err
	}
	return publishValidatedSourceApproval(ctx, record, approval.path, func() (direnvSourceApproval, error) {
		return preparer.validatedSourceApproval(ctx, approval)
	})
}

func publishValidatedSourceApproval(ctx context.Context, record direnvSourceApproval, path string, validate func() (direnvSourceApproval, error)) error {
	dir, err := direnvAllowDir(record.configDir)
	if err != nil {
		return err
	}
	// An explicit primary marker was verified in this existing store. Hold
	// the lock across publication, final validation, and any rollback.
	release, err := lockDirenvApprovalStore(ctx, dir)
	if err != nil {
		return fmt.Errorf("lock direnv approval store: %w", err)
	}
	defer release()
	created, err := publishDirenvAllow(record.configDir, path, record.targetKey)
	if err != nil {
		return fmt.Errorf("approve %s with direnv: %w", path, err)
	}
	current, err := validate()
	if err == nil && (current.targetKey != record.targetKey || current.targetStatus != direnvAllowed || current.configDir != record.configDir) {
		err = fmt.Errorf("direnv did not approve %s; its loader or approval may have changed", path)
	}
	if err != nil {
		return errors.Join(err, created.rollback())
	}
	return nil
}
