package cli

import (
	"bytes"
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
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@v5
      - run: make lint
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@v5
      - run: go test ./...
  reusable:
    uses: org/repo/.github/workflows/shared.yml@v1
`)
	writeFile(t, filepath.Join(root, ".github", "workflows", "release.yml"), `name: Release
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

	findings := auditCIWorkflows(root)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings for clean workflows, got %#v", findings)
	}
}

func TestAuditCIWorkflowsBlocksMissingConcurrencyAndTimeout(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".github", "workflows", "ci.yml"), `name: CI
on: [pull_request]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - run: make test
  zero_timeout:
    runs-on: ubuntu-latest
    timeout-minutes: 0
    steps:
      - run: echo bad
`)

	findings := auditCIWorkflows(root)
	issues := findingsIssues(findings)
	for _, want := range []string{
		"pull-request workflow is missing `concurrency.cancel-in-progress: true`",
		"workflow job `build` is missing explicit `timeout-minutes`",
		"workflow job `zero_timeout` is missing explicit `timeout-minutes`",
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
}

func TestAuditCIWorkflowsRejectsCancelInProgressFalseAndAcceptsJobLevel(t *testing.T) {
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
	writeFile(t, filepath.Join(root, ".github", "workflows", "job-level.yml"), `name: JobLevel
on: pull_request
jobs:
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    concurrency:
      group: test-${{ github.ref }}
      cancel-in-progress: true
    steps:
      - run: go test ./...
`)

	findings := auditCIWorkflows(root)
	if len(findings) != 1 || !strings.HasSuffix(findings[0].FilePath, "false.yml") {
		t.Fatalf("expected exactly one finding on false.yml, got %#v", findings)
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

func TestAuditCIWorkflowsIgnoresPullRequestTargetConcurrencyAndInvalidYAML(t *testing.T) {
	root := t.TempDir()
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
	writeFile(t, filepath.Join(root, ".github", "workflows", "broken.yml"), "jobs: [invalid\n")

	findings := auditCIWorkflows(root)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for broken.yml only, got %#v", findings)
	}
	if findings[0].Severity != reconcileSeverityError || !strings.HasSuffix(findings[0].FilePath, "broken.yml") {
		t.Fatalf("unexpected finding: %#v", findings[0])
	}
}
