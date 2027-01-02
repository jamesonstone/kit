package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func optInProfileForPreview() (*projectprofile.Profile, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return optInProfileAt(cwd)
}

func optInProfileAt(cwd string) (*projectprofile.Profile, error) {
	profile, err := projectprofile.Resolve(cwd)
	if err != nil || profile == nil {
		return profile, err
	}
	// An ambiguous nested .kit.yaml must not silently switch mutating
	// commands back to repository writes within the enrolled source tree.
	if err := verifyProfileScope(cwd, profile); err != nil {
		return nil, err
	}
	return profile, guardProfileArtifacts(profile)
}

func verifyProfileScope(cwd string, profile *projectprofile.Profile) error {
	root, err := filepath.Abs(cwd)
	if err != nil {
		return err
	}
	root = resolvedOrClean(root)
	relative, err := filepath.Rel(profile.SourceRoot, root)
	if err != nil || !filepath.IsLocal(relative) {
		return nil
	}
	for dir := root; dir != profile.SourceRoot; dir = filepath.Dir(dir) {
		if dir == profile.ArtifactRoot || dir == profile.WorkingRoot {
			return nil
		}
		if config.Exists(dir) {
			return fmt.Errorf("ambiguous kit configuration at %s inside an enrolled checkout; run from the source root or use a separately enrolled Git checkout", filepath.Join(dir, config.ConfigFileName))
		}
	}
	return nil
}

func resolveOptInProfile() (*projectprofile.Profile, error) {
	profile, err := optInProfileForPreview()
	if err != nil || profile == nil {
		return profile, err
	}
	return profile, initializeProfileArtifacts(context.Background(), profile)
}

// Owned artifact handling must never interpret symlinks as instructions or as
// writable paths outside the selected profile. Missing lanes can be provisioned.
func guardProfileArtifacts(profile *projectprofile.Profile) error {
	if err := profile.VerifyStorage(); err != nil {
		return err
	}
	for _, root := range []string{profile.ArtifactRoot, profile.WorkingRoot} {
		if root == "" {
			continue
		}
		if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("profile artifact must be a regular file or directory: %s", path)
			}
			return verifyProfileFileLinks(path, info)
		}); err != nil {
			return err
		}
	}
	return nil
}

func initializeProfileArtifacts(ctx context.Context, profile *projectprofile.Profile) error {
	if err := profile.EnsureStorage(); err != nil {
		return err
	}
	if err := guardProfileArtifacts(profile); err != nil {
		return err
	}
	if config.Exists(profile.ArtifactRoot) {
		return nil
	}
	release, err := profile.LockArtifacts(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := guardProfileArtifacts(profile); err != nil {
		return err
	}
	if config.Exists(profile.ArtifactRoot) {
		return nil
	}
	cfg, err := profileBootstrapSeed(profile)
	if err != nil {
		return err
	}
	plan, err := buildInitRefreshPlan(ctx, profile.ArtifactRoot, initRefreshOptions{seed: cfg, profile: true})
	if err != nil {
		return err
	}
	return applyInitRefreshFileChangesAtomically(profileBootstrapChanges(plan.changes))
}

func profileBootstrapSeed(profile *projectprofile.Profile) (*config.Config, error) {
	issues, err := loadProfileIssuePolicy(profile)
	if err != nil {
		return nil, err
	}
	cfg := defaultInitConfig()
	cfg.Issues = issues
	cfg.GitHub.Repository = profile.Repo
	return cfg, nil
}

// Publish the configuration last so a reader never sees partially initialized
// shared artifacts as a completed enrollment.
func profileBootstrapChanges(changes []initRefreshFileChange) []initRefreshFileChange {
	for i, change := range changes {
		if change.relativePath == config.ConfigFileName {
			copy(changes[i:], changes[i+1:])
			changes[len(changes)-1] = change
			break
		}
	}
	return changes
}

func registeredInitMode(cmd *cobra.Command) (projectprofile.Mode, error) {
	local, _ := cmd.Flags().GetBool("uncommitted")
	external, _ := cmd.Flags().GetBool("external")
	if local && external {
		return "", fmt.Errorf("choose --uncommitted or --external")
	}
	if external {
		return projectprofile.External, nil
	}
	if local {
		return projectprofile.CheckoutLocal, nil
	}
	return "", nil
}

func runOptInInit(cmd *cobra.Command, cwd string, mode projectprofile.Mode) error {
	if initMint || initIssueTemplate || mintSelectionRequested(initMintSelection) || initAllowOverwrite || initCopy {
		return fmt.Errorf("remove source scaffold or clipboard flags when initializing a Kit profile")
	}
	if skills, _ := cmd.Flags().GetBool("agent-skills"); skills {
		return fmt.Errorf("use repository mode for Agent Skills scaffolding")
	}
	if cmd.Flags().Changed("agent-skill-link-root") {
		return fmt.Errorf("use repository mode for Agent Skills discovery roots")
	}

	cfg := defaultInitConfig()
	if err := selectInitIssueProvider(cmd, cfg); err != nil {
		return err
	}
	if err := rejectSourceCardAutomation(cwd); err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if initPlanDryRun {
		_, err := fmt.Fprintf(out, "Would enroll this checkout in %s Kit storage and prepare local guidance. No files written.\n", mode)
		return err
	}
	profile, err := projectprofile.Enroll(cwd, mode)
	if err != nil {
		return err
	}
	if err := profile.EnsureStorage(); err != nil {
		return err
	}
	explicitIssues := cmd.Flags().Changed("issue-provider") || cfg.Issues.Provider != ""
	if err := initializeProfileIssuePolicy(profile, cfg.Issues, explicitIssues); err != nil {
		return err
	}
	if err := initializeProfileArtifacts(cmd.Context(), profile); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "Kit profile: %s\nProject: %s\nArtifacts: %s\n", profile.Mode, profile.Repo, profile.ArtifactRoot); err != nil {
		return err
	}
	issues, err := loadProfileIssuePolicy(profile)
	if err != nil {
		return err
	}
	if err := printIssueBranchPrefix(out, issues.BranchPrefix()); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Start an agent session in the source checkout and give it the output of kit profile guidance.")
	return err
}

func rejectSourceCardAutomation(cwd string) error {
	root, err := runGit(cwd, "rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("locate the source Git checkout: %w", err)
	}
	root = strings.TrimSpace(root)
	tracked, err := runGit(root, "ls-files", "-z", "--", ".github/workflows/")
	if err != nil {
		return fmt.Errorf("inspect tracked workflow paths: %w", err)
	}
	if err := inspectTrackedCardWorkflows(root, "", tracked); err != nil {
		return err
	}

	ref, err := runGit(root, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD")
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil // This checkout has no remote default branch ref.
		}
		return fmt.Errorf("locate the local remote default branch: %w", err)
	}
	ref = strings.TrimSpace(ref)
	tracked, err = runGit(root, "ls-tree", "-r", "--name-only", "-z", ref, "--", ".github/workflows/")
	if err != nil {
		return fmt.Errorf("inspect default-branch workflow paths: %w", err)
	}
	return inspectTrackedCardWorkflows(root, ref, tracked)
}

func inspectTrackedCardWorkflows(root, ref, tracked string) error {
	// Read Git objects so worktree deletions, modifications, and symlinks
	// cannot hide tracked automation.
	for _, name := range strings.Split(tracked, "\x00") {
		if name == "" {
			continue
		}
		if name == applicationCardWorkflowPath {
			return fmt.Errorf("existing application card automation at %s needs review before opting in", name)
		}
		contents, err := runGit(root, "show", ref+":"+name)
		if err != nil {
			return fmt.Errorf("inspect tracked workflow %s: %w", name, err)
		}
		if strings.Contains(contents, "# Kit-managed application card workflow.") {
			return fmt.Errorf("existing application card automation at %s needs review before opting in", name)
		}
	}
	return nil
}
