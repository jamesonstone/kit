package agentskills

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
)

//go:embed guide.md
var authoringGuide string

// Plan creates a read-only view of the additions and diagnostics for this
// checkout. The caller supplies only roots explicitly enabled for the project.
func Plan(projectRoot string, linkRoots []string, protected ...string) ([]Creation, []Finding) {
	if overlapsAny(canonicalRoot, protected) {
		return nil, []Finding{problem(canonicalRoot, "canonical skills overlap Git metadata")}
	}
	root, err := os.OpenRoot(projectRoot)
	if err != nil {
		return nil, []Finding{problem(canonicalRoot, "cannot open project: %v", err)}
	}
	defer func() { _ = root.Close() }()
	names, findings := scan(root)
	roots, rootFindings := discoveryRoots(root, linkRoots, protected)
	findings = append(findings, rootFindings...)

	var changes []Creation
	dir, err := openDirectory(root, canonicalRoot, false)
	switch {
	case err == nil:
		_, err := dir.Lstat("README.md")
		_ = dir.Close()
		if errors.Is(err, os.ErrNotExist) {
			changes = append(changes, guideCreation(projectRoot))
		} else if err != nil {
			findings = append(findings, problem(GuidePath, "cannot inspect guide: %v", err))
		}
	case errors.Is(err, os.ErrNotExist):
		changes = append(changes, guideCreation(projectRoot))
	}

	for _, path := range roots {
		links, conflicts := planLinks(root, projectRoot, path, names)
		changes = append(changes, links...)
		findings = append(findings, conflicts...)
	}
	return changes, findings
}

func guideCreation(projectRoot string) Creation {
	return Creation{projectRoot: projectRoot, Path: GuidePath, Content: authoringGuide}
}

func discoveryRoots(root *os.Root, values, protected []string) ([]string, []Finding) {
	var candidates, roots []string
	var findings []Finding
	for _, value := range values {
		path, err := discoveryPath(value)
		if err != nil {
			findings = append(findings, problem(".kit.yaml", "discovery root %q %s", value, err))
			continue
		}
		candidates = append(candidates, path)
	}
	for i, candidate := range candidates {
		conflict := false
		for j, other := range candidates {
			if i != j && Overlap(candidate, other) {
				findings = append(findings, problem(candidate, "discovery root overlaps configured root %q", other))
				conflict = true
				break
			}
		}
		if conflict {
			continue
		}
		if overlapsAny(candidate, protected) {
			findings = append(findings, problem(candidate, "discovery root overlaps Git metadata"))
			continue
		}
		dir, err := openDirectory(root, candidate, false)
		if err == nil {
			_ = dir.Close()
		} else if !errors.Is(err, os.ErrNotExist) {
			findings = append(findings, problem(candidate, "cannot use discovery root: %v", err))
			continue
		}
		roots = append(roots, candidate)
	}
	return roots, findings
}

func planLinks(root *os.Root, projectRoot, destination string, names []string) ([]Creation, []Finding) {
	if len(names) == 0 {
		return nil, nil
	}
	dir, err := openDirectory(root, destination, false)
	if err == nil {
		defer func() { _ = dir.Close() }()
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, []Finding{problem(destination, "cannot use discovery root: %v", err)}
	}

	var changes []Creation
	var findings []Finding
	for _, name := range names {
		link := path.Join(destination, name)
		target, err := filepath.Rel(filepath.FromSlash(destination), filepath.Join(canonicalRoot, name))
		if err != nil {
			findings = append(findings, problem(link, "cannot calculate relative target: %v", err))
			continue
		}
		target = filepath.ToSlash(target)
		if dir != nil {
			_, err := dir.Lstat(name)
			if err == nil {
				if matchingLink(root, dir, link, name) {
					continue
				}
				findings = append(findings, problem(link, "destination is occupied; kept existing entry"))
				continue
			}
			if !errors.Is(err, os.ErrNotExist) {
				findings = append(findings, problem(link, "cannot inspect destination: %v", err))
				continue
			}
		}
		changes = append(changes, Creation{projectRoot: projectRoot, Path: link, Target: target})
	}
	return changes, findings
}

func matchingLink(root, dir *os.Root, link, name string) bool {
	existing, err := dir.Readlink(name)
	if err != nil || filepath.IsAbs(existing) || filepath.VolumeName(existing) != "" {
		return false
	}
	linked, err := root.Stat(filepath.FromSlash(link))
	if err != nil || !linked.IsDir() {
		return false
	}
	canonical, err := root.Stat(filepath.Join(canonicalRoot, name))
	return err == nil && os.SameFile(linked, canonical)
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: %s", f.Path, f.Message)
}
