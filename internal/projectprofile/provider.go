package projectprofile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const githubHost = "github.com"

var repoName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_.-]+$`)

type checkout struct {
	root     string
	common   string
	worktree string
	origin   string
}

type repository struct {
	ID   int64  `json:"id"`
	Name string `json:"full_name"`
}

type verifyRepository func(root, name string) (repository, error)

func githubRepository(path, name string) (repository, error) {
	output, err := run(path, "gh", "api", "--hostname", githubHost, "repos/"+name)
	if err != nil {
		return repository{}, fmt.Errorf("verify GitHub repository %s: %w", name, err)
	}

	var repo repository
	if err := json.Unmarshal(output, &repo); err != nil {
		return repository{}, fmt.Errorf("decode GitHub repository identity: %w", err)
	}
	if repo.ID <= 0 || !validRepositoryName(repo.Name) {
		return repository{}, errors.New("incomplete repository identity from GitHub")
	}
	return repo, nil
}

func validRepositoryName(name string) bool {
	if !repoName.MatchString(name) {
		return false
	}
	_, project, _ := strings.Cut(name, "/")
	return project != "." && project != ".."
}

// parseOrigin accepts GitHub.com clone URLs without sending credentials to a
// host taken from a repository's configuration.
func parseOrigin(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if rest, ok := strings.CutPrefix(value, "git@github.com:"); ok {
		value = "ssh://git@github.com/" + rest
	}
	origin, err := url.Parse(value)
	if err != nil || !strings.EqualFold(origin.Host, githubHost) || origin.RawQuery != "" || origin.Fragment != "" ||
		(origin.Scheme != "ssh" && origin.Scheme != "https" && origin.Scheme != "git") {
		return "", errors.New("origin must be a GitHub.com repository")
	}
	name := strings.TrimSuffix(strings.TrimPrefix(origin.Path, "/"), ".git")
	if !validRepositoryName(name) {
		return "", errors.New("origin must identify one GitHub repository")
	}
	return name, nil
}

func inspectCheckout(cwd string) (checkout, error) {
	output, err := run(cwd, "git", "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir", "--absolute-git-dir")
	if err != nil {
		return checkout{}, err
	}
	paths := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(paths) != 3 {
		return checkout{}, errors.New("unexpected worktree metadata from Git")
	}
	for index, path := range paths {
		paths[index], err = filepath.EvalSymlinks(strings.TrimSuffix(path, "\r"))
		if err != nil {
			return checkout{}, fmt.Errorf("resolve Git worktree path: %w", err)
		}
	}
	input, err := filepath.Abs(cwd)
	if err != nil {
		return checkout{}, fmt.Errorf("resolve working directory: %w", err)
	}
	input, err = filepath.EvalSymlinks(input)
	if err != nil || !withinPath(paths[0], input) {
		return checkout{}, errors.New("working directory is outside the Git worktree")
	}
	return checkout{root: paths[0], common: paths[1], worktree: paths[2]}, nil
}

type worktree struct {
	path string
	bare bool
}

func inspectWorktrees(source string) ([]worktree, error) {
	output, err := run(source, "git", "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, fmt.Errorf("list Git worktrees: %w", err)
	}
	var worktrees []worktree
	for _, record := range strings.Split(strings.TrimSuffix(string(output), "\x00\x00"), "\x00\x00") {
		fields := strings.Split(strings.TrimSuffix(record, "\x00"), "\x00")
		path, ok := strings.CutPrefix(fields[0], "worktree ")
		if !ok || !filepath.IsAbs(path) {
			return nil, errors.New("unexpected worktree path from Git")
		}
		physical, err := physicalPath(path)
		if err != nil {
			return nil, fmt.Errorf("resolve worktree location: %w", err)
		}
		worktrees = append(worktrees, worktree{path: physical, bare: slices.Contains(fields[1:], "bare")})
	}
	if len(worktrees) == 0 {
		return nil, errors.New("no worktrees reported by Git")
	}
	return worktrees, nil
}

func (c *checkout) readOrigin() error {
	// The raw configured origin is the identity to verify. git remote
	// get-url can apply insteadOf rewrites for SSH transport.
	output, err := run(c.root, "git", "config", "--get-all", "remote.origin.url")
	if err != nil {
		return errors.New("the checkout has no configured origin")
	}
	raw := strings.TrimSpace(string(output))
	if strings.ContainsAny(raw, "\r\n") {
		return errors.New("origin has multiple URLs")
	}
	c.origin, err = parseOrigin(raw)
	return err
}

func (c checkout) laneRef() (string, error) {
	output, err := run(c.root, "git", "symbolic-ref", "--quiet", "HEAD")
	if err == nil {
		return strings.TrimSpace(string(output)), nil
	}
	var failure *exec.ExitError
	if !errors.As(err, &failure) || failure.ExitCode() != 1 {
		return "", fmt.Errorf("read working branch: %w", err)
	}
	output, err = run(c.root, "git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("read detached checkout revision: %w", err)
	}
	return "detached:" + strings.TrimSpace(string(output)), nil
}

func run(cwd, command string, arguments ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, arguments...)
	cmd.Dir = cwd
	output, err := cmd.Output()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return output, err
}
