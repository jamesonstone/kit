package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jamesonstone/kit/v3/internal/agentskills"
	"github.com/jamesonstone/kit/v3/internal/document"
)

type initRefreshFileChange struct {
	skill              *agentskills.Creation
	strictMintWorkflow bool
	relativePath       string
	absolutePath       string
	before             string
	after              string
	result             instructionFileWriteResult
}

func applyInitRefreshFileChangesAtomically(changes []initRefreshFileChange) error {
	return applyInitRefreshFileChangesAtomicallyWithRollback(changes, rollbackInitRefreshFileChange)
}

func applyInitRefreshFileChangesAtomicallyWithRollback(
	changes []initRefreshFileChange,
	rollback func(initRefreshFileChange) error,
) error {
	return applyInitRefreshFileChangesWithWriter(changes, rollback, applyInitRefreshFileChange)
}

func applyInitRefreshFileChangesWithWriter(changes []initRefreshFileChange, rollback func(initRefreshFileChange) error, write func(initRefreshFileChange) error) error {
	if err := validateMintWorkflowChanges(changes); err != nil {
		return err
	}
	applied := make([]initRefreshFileChange, 0, len(changes))
	for _, change := range changes {
		if change.skill != nil {
			continue
		}
		if err := write(change); err != nil {
			var rollbackErrors []string
			for i := len(applied) - 1; i >= 0; i-- {
				if rollbackErr := rollback(applied[i]); rollbackErr != nil {
					rollbackErrors = append(rollbackErrors, fmt.Sprintf("failed to roll back %s: %v", applied[i].relativePath, rollbackErr))
				}
			}
			if len(rollbackErrors) > 0 {
				return fmt.Errorf("%w; rollback failed: %s", err, strings.Join(rollbackErrors, "; "))
			}
			return err
		}
		if change.result != instructionFileSkipped {
			applied = append(applied, change)
		}
	}
	// Skill additions follow the regular file transaction. Preserve completed
	// additions on failure so a concurrent replacement can never be unlinked.
	for _, change := range changes {
		if change.skill != nil && change.result == instructionFileCreated {
			if err := write(change); err != nil {
				return fmt.Errorf("%w; completed project writes were kept; rerun reconcile after resolving the error", err)
			}
		}
	}
	return nil
}

func rollbackInitRefreshFileChange(change initRefreshFileChange) error {
	if change.strictMintWorkflow {
		return rollbackMintWorkflowChange(change)
	}
	if change.result == instructionFileRemoved {
		return document.Write(change.absolutePath, change.before)
	}
	if change.result == instructionFileCreated {
		return os.Remove(change.absolutePath)
	}
	return document.Write(change.absolutePath, change.before)
}

func newInitRefreshFileChange(
	projectRoot string,
	relativePath string,
	before string,
	after string,
	result instructionFileWriteResult,
) *initRefreshFileChange {
	relativePath = filepath.ToSlash(relativePath)
	return &initRefreshFileChange{
		relativePath: relativePath,
		absolutePath: filepath.Join(projectRoot, filepath.FromSlash(relativePath)),
		before:       before,
		after:        after,
		result:       result,
	}
}

func applyInitRefreshFileChange(change initRefreshFileChange) error {
	if change.skill != nil {
		return change.skill.Apply()
	}
	if change.strictMintWorkflow {
		return applyMintWorkflowChange(change)
	}
	if change.result == instructionFileSkipped {
		return nil
	}
	if change.result == instructionFileRemoved {
		if err := os.Remove(change.absolutePath); err != nil {
			return fmt.Errorf("failed to remove %s: %w", change.relativePath, err)
		}
		removeEmptyRetiredDirectories(change.absolutePath)
		return nil
	}
	if err := document.Write(change.absolutePath, change.after); err != nil {
		return fmt.Errorf("failed to write %s: %w", change.relativePath, err)
	}
	return nil
}
