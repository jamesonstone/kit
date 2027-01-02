package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jamesonstone/kit/v3/internal/applicationcard"
	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/spf13/cobra"
)

func runApplicationCardReconcile(cmd *cobra.Command, args []string) error {
	if len(args) > 0 || reconcileAll || reconcileForce || reconcileIssueTemplate || len(reconcileRefreshFiles) > 0 ||
		reconcileMint || reconcileMintWorkflows || mintSelectionRequested(reconcileMintSelection) {
		return fmt.Errorf("--application-card can only be combined with --dry-run and --diff")
	}
	if reconcileDiff && !reconcileDryRun {
		return fmt.Errorf("--diff requires --dry-run")
	}
	profile, err := optInProfileForPreview()
	if err != nil {
		return err
	}
	if profile != nil {
		return runProfileReconcile(cmd, profile, nil, []string{readmePath})
	}
	root, err := config.FindProjectRoot()
	if err != nil {
		return err
	}
	plan, err := planApplicationCard(root)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if plan.result == instructionFileSkipped {
		if findings := auditApplicationCard(root); len(findings) > 0 {
			_, err = fmt.Fprintf(out, "README needs manual review (%s). No insertion planned.\n", findings[0].Issue)
			return err
		}
		_, err = fmt.Fprintln(out, "README already contains an application card.")
		return err
	}
	target, err := resolveReconcileTarget(out, root, reconcileDryRun, false)
	if err != nil {
		return err
	}
	if target.worktree {
		plan, err = planApplicationCard(target.projectRoot)
		if err != nil {
			return err
		}
	}
	changes, _, notes := guardLinkedTargets(target.projectRoot, []initRefreshFileChange{plan})
	for _, note := range notes {
		if _, err := fmt.Fprintln(out, note); err != nil {
			return err
		}
	}
	if err := printPrewritePlan(out, changes, nil); err != nil {
		return err
	}
	if reconcileDryRun {
		printInitRefreshDryRun(changes, recountInitRefreshStats(changes), initRefreshOptions{diff: reconcileDiff})
		return nil
	}
	if err := applyInitRefreshFileChangesAtomically(changes); err != nil {
		return err
	}
	if target.worktree {
		printReconcileWorktreeNextSteps(out, target, false)
	}
	return nil
}

func planApplicationCard(root string) (initRefreshFileChange, error) {
	return planApplicationCardForName(root, filepath.Base(root))
}

func planApplicationCardForName(root, name string) (initRefreshFileChange, error) {
	relativePath, err := readmePathIn(root)
	if err != nil {
		return initRefreshFileChange{}, err
	}
	path := filepath.Join(root, relativePath)
	before, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return initRefreshFileChange{}, fmt.Errorf("read %s: %w", relativePath, err)
	}
	result := instructionFileMerged
	after := string(before)
	if len(before) == 0 {
		after = newReadmeStarterForName(name, "")
	}
	if errors.Is(err, os.ErrNotExist) {
		result = instructionFileCreated
	}
	after = applicationcard.Insert(after)
	if after == string(before) {
		result = instructionFileSkipped
	}
	return *newInitRefreshFileChange(root, relativePath, string(before), after, result), nil
}

func auditApplicationCard(root string) []reconcileFinding {
	relativePath, err := readmePathIn(root)
	if err != nil {
		return []reconcileFinding{applicationCardAdvisory(filepath.Join(root, readmePath), err.Error())}
	}
	path := filepath.Join(root, relativePath)
	content, err := os.ReadFile(path)
	issue := "missing README application card"
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		issue = "unable to read the README application card"
	} else {
		switch applicationcard.Inspect(string(content)) {
		case applicationcard.Present:
			return nil
		case applicationcard.Malformed:
			issue = "malformed or duplicate README application card"
		}
	}
	return []reconcileFinding{applicationCardAdvisory(path, issue)}
}

func applicationCardAdvisory(path, issue string) reconcileFinding {
	finding := newFinding(reconcileSeverityWarning, path, issue, "review the README and use the Application card field set in the Kit-managed agent contract")
	finding.NonBlocking = true
	return finding
}

func upsertReadmeCardAndMaintainers(readme, owner, ownerType string) string {
	return upsertReadmeMaintainersSection(applicationcard.Insert(readme), owner, ownerType)
}

func insertReadmeBadgeAfterCard(readme string, insertAt int, block string) string {
	insertAt += applicationcard.AfterLeadingCard(readme[insertAt:])
	return joinReadmeParts(readme[:insertAt], block, readme[insertAt:])
}
