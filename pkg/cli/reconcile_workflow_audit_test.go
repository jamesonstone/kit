package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/config"
)

func TestAuditCIWorkflowsPassesCleanWorkflows(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".github", "workflows", "ci.yml"), `name: CI
on:
  pull_request:
  push:
    branches: [main]
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: ${{ github.ref != 'refs/heads/main' }}
jobs:
  lint:
    runs-on: ubuntu-latest
    timeout-minutes: &default_timeout 1.5
    steps:
      - uses: actions/checkout@v5
      - run: make lint
  lint_alias:
    runs-on: ubuntu-latest
    timeout-minutes: *default_timeout
    steps:
      - uses: actions/checkout@v5
      - run: make vet
  test:
    runs-on: ubuntu-latest
    timeout-minutes: ${{ inputs.timeout || 10 }}
    steps:
      - uses: actions/checkout@v5
      - run: go test ./...
  reusable:
    uses: org/repo/.github/workflows/shared.yml@v1
`)
	writeFile(t, filepath.Join(root, ".github", "workflows", "release.yaml"), `name: Release
on:
  push:
    tags: ["v*"]
concurrency:
  group: release
  cancel-in-progress: false
jobs:
  publish:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - uses: actions/checkout@v5
        with:
          fetch-depth: 0
      - run: echo release
`)
	writeFile(t, filepath.Join(root, ".github", "workflows", "cleanup.yml"), `name: PR Cleanup
on:
  pull_request:
    types: [closed]
jobs:
  cleanup:
    runs-on: ubuntu-latest
    timeout-minutes: 5
    steps:
      - run: echo cleanup
`)

	if findings := auditCIWorkflows(root); len(findings) != 0 {
		t.Fatalf("expected 0 findings for clean workflows, got %#v", findings)
	}
}

func TestAuditCIWorkflowsBlocksMissingConcurrencyAndTimeout(t *testing.T) {
	root := setupCoherentProjectForCheck(t)
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, ".github", "workflows", "ci.yml"), `name: CI
on: [pull_request]
jobs:
  build: &no_timeout_job
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - run: make test
  build_alias: *no_timeout_job
  zero_timeout:
    runs-on: ubuntu-latest
    timeout-minutes: 0
    steps:
      - run: echo bad
  neg_timeout:
    runs-on: ubuntu-latest
    timeout-minutes: -5
    steps:
      - run: echo bad
`)

	findings := auditCIWorkflows(root)
	issues := findingsIssues(findings)
	for _, want := range []string{
		"pull-request workflow is missing `concurrency.cancel-in-progress: true`",
		"workflow job `build` has missing or non-positive `timeout-minutes`",
		"workflow job `build_alias` has missing or non-positive `timeout-minutes`",
		"workflow job `zero_timeout` has missing or non-positive `timeout-minutes`",
		"workflow job `neg_timeout` has missing or non-positive `timeout-minutes`",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("expected finding %q, got:\n%s", want, issues)
		}
	}
	for _, f := range findings {
		if f.NonBlocking {
			t.Errorf("expected blocking finding, got non-blocking %#v", f)
		}
	}

	var out bytes.Buffer
	err = checkProjectContractTo(&out, root, cfg)
	if err == nil || !strings.Contains(err.Error(), "project validation failed") {
		t.Fatalf("expected checkProjectContractTo to fail on blocking workflow hygiene findings, got err=%v\n%s", err, out.String())
	}
}

func TestAuditCIWorkflowsJobLevelAndReusableCallerConcurrency(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".github", "workflows", "false.yml"), `name: FalseCancel
on: pull_request
concurrency:
  group: pr-${{ github.ref }}
  cancel-in-progress: false
jobs:
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - run: go test ./...
`)
	writeFile(t, filepath.Join(root, ".github", "workflows", "no-group.yml"), `name: MissingGroup
on: pull_request
concurrency:
  cancel-in-progress: true
jobs:
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - run: go test ./...
`)
	writeFile(t, filepath.Join(root, ".github", "workflows", "reusable-ok.yml"), `name: ReusableOK
on: pull_request
jobs:
  call:
    uses: org/repo/.github/workflows/ci.yml@v1
    concurrency:
      group: call-${{ github.ref }}
      cancel-in-progress: true
`)
	writeFile(t, filepath.Join(root, ".github", "workflows", "reusable-missing.yml"), `name: ReusableMissing
on: pull_request
jobs:
  local:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    concurrency:
      group: local-${{ github.ref }}
      cancel-in-progress: true
    steps:
      - run: go test ./...
  call:
    uses: org/repo/.github/workflows/ci.yml@v1
`)

	findings := auditCIWorkflows(root)
	if len(findings) != 3 {
		t.Fatalf("expected 3 findings (false.yml, no-group.yml, reusable-missing.yml), got %#v", findings)
	}
	issues := findingsIssues(findings)
	for _, wantFile := range []string{"false.yml", "no-group.yml", "reusable-missing.yml"} {
		found := false
		for _, f := range findings {
			if strings.HasSuffix(f.FilePath, wantFile) {
				found = true
			}
		}
		if !found {
			t.Errorf("expected finding for %s, got %s", wantFile, issues)
		}
	}
}

func TestAuditCIWorkflowsNonBlockingAdvisoriesForFetchDepthAndSerialSteps(t *testing.T) {
	root := setupCoherentProjectForCheck(t)
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, ".github", "workflows", "ci.yml"), `name: CI
on:
  pull_request:
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: true
jobs:
  all:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - uses: actions/checkout@v5
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v6
        with:
          cache: true
      - run: gofmt -l .
      - run: go vet ./...
      - run: go test ./...
      - uses: golangci/golangci-lint-action@v8
`)

	findings := auditCIWorkflows(root)
	issues := findingsIssues(findings)
	for _, want := range []string{
		"checks out full git history (`fetch-depth: 0`)",
		"runs 4 check steps sequentially in a single job `all`",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("expected advisory %q, got:\n%s", want, issues)
		}
	}
	for _, f := range findings {
		if !f.NonBlocking {
			t.Errorf("expected non-blocking advisory, got blocking %#v", f)
		}
	}

	var out bytes.Buffer
	if err := checkProjectContractTo(&out, root, cfg); err != nil {
		t.Fatalf("advisories should not fail checkProjectContractTo: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "Compatibility advisories do not block") {
		t.Fatalf("expected advisory summary, got:\n%s", out.String())
	}
}

func TestAuditCIWorkflowsPullRequestTargetInvalidYAMLAndSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.yml")
	writeFile(t, outside, "jobs: [broken\n")
	writeFile(t, filepath.Join(root, ".github", "workflows", "auto.yml"), `name: Auto
on:
  pull_request_target:
    types: [opened]
jobs:
  assign:
    runs-on: ubuntu-latest
    timeout-minutes: 5
    steps:
      - uses: actions/github-script@v9
`)
	if err := os.Symlink(outside, filepath.Join(root, ".github", "workflows", "link.yml")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, ".github", "workflows", "broken.yml"), "jobs: [invalid\n")

	findings := auditCIWorkflows(root)
	if len(findings) != 1 || findings[0].Severity != reconcileSeverityError || !strings.HasSuffix(findings[0].FilePath, "broken.yml") {
		t.Fatalf("expected 1 error finding for broken.yml only, got %#v", findings)
	}

	linkedRoot := t.TempDir()
	outsideGH := filepath.Join(t.TempDir(), "gh")
	writeFile(t, filepath.Join(outsideGH, "workflows", "broken.yml"), "jobs: [invalid\n")
	if err := os.Symlink(outsideGH, filepath.Join(linkedRoot, ".github")); err != nil {
		t.Fatal(err)
	}
	if got := auditCIWorkflows(linkedRoot); len(got) != 0 {
		t.Fatalf("expected symlinked .github to be skipped, got %#v", got)
	}
}
