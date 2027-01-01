package specarchive

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	repositoryName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_.-]+$`)
	fullOID        = regexp.MustCompile(`^[a-f0-9]{40}$`)
)

type commandRunner func(context.Context, string, string, ...string) ([]byte, error)

func runCommand(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	return cmd.Output()
}

type pullRequest struct {
	Number   int       `json:"number"`
	State    string    `json:"state"`
	Draft    bool      `json:"draft"`
	Merged   bool      `json:"merged"`
	MergedAt time.Time `json:"merged_at"`
	MergeOID string    `json:"merge_commit_sha"`
	Head     prRef     `json:"head"`
	Base     prRef     `json:"base"`
}

type prRef struct {
	Name string `json:"ref"`
	OID  string `json:"sha"`
	Repo prRepo `json:"repo"`
}

type prRepo struct {
	ID   int64  `json:"id"`
	Name string `json:"full_name"`
}

func (s *Store) readPR(ctx context.Context, sourceRoot string, number int) (pullRequest, error) {
	if number < 1 {
		return pullRequest{}, fmt.Errorf("PR number must be positive")
	}
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	endpoint := "repos/" + s.repo + "/pulls/" + strconv.Itoa(number)
	raw, err := s.run(ctx, sourceRoot, "gh", "api", "--hostname", "github.com", endpoint)
	if err != nil {
		return pullRequest{}, fmt.Errorf("verify GitHub PR %s#%d: %w", s.repo, number, err)
	}
	var pr pullRequest
	if err := json.Unmarshal(raw, &pr); err != nil {
		return pullRequest{}, fmt.Errorf("read GitHub PR %s#%d: %w", s.repo, number, err)
	}
	if pr.Number != number || pr.Base.Repo.ID != s.repoID || pr.Head.Repo.ID != s.repoID ||
		!strings.EqualFold(pr.Base.Repo.Name, s.repo) || !strings.EqualFold(pr.Head.Repo.Name, s.repo) {
		return pullRequest{}, fmt.Errorf("PR %d does not have both branches in the enrolled repository %s", number, s.repo)
	}
	if !fullOID.MatchString(pr.Head.OID) || pr.Head.Name == "" {
		return pullRequest{}, fmt.Errorf("PR %d has no verified GitHub head revision or branch", number)
	}
	return pr, nil
}

func (s *Store) verifyCheckoutHead(ctx context.Context, sourceRoot string, pr pullRequest) error {
	branch, err := s.run(ctx, sourceRoot, "git", "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return fmt.Errorf("read current Git branch: %w", err)
	}
	if strings.TrimSpace(string(branch)) != "refs/heads/"+pr.Head.Name {
		return fmt.Errorf("current Git branch does not match PR %d head branch %q", pr.Number, pr.Head.Name)
	}
	head, err := s.run(ctx, sourceRoot, "git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return fmt.Errorf("read current Git head: %w", err)
	}
	if strings.TrimSpace(string(head)) != pr.Head.OID {
		return fmt.Errorf("current Git head does not match PR %d head %s", pr.Number, pr.Head.OID)
	}
	if _, err := s.run(ctx, sourceRoot, "git", "diff", "--quiet", "HEAD", "--"); err != nil {
		return fmt.Errorf("verify clean tracked files at PR %d head: %w", pr.Number, err)
	}
	return nil
}
