// Package agentskills validates and plans local Agent Skills bundles.
package agentskills

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
)

const GuidePath = canonicalRoot + "/README.md"

type Finding struct {
	Path     string
	Message  string
	Advisory bool
}

func Audit(projectRoot string, protected ...string) []Finding {
	if overlapsAny(canonicalRoot, protected) {
		return []Finding{problem(canonicalRoot, "canonical skills overlap Git metadata")}
	}
	root, err := os.OpenRoot(projectRoot)
	if err != nil {
		return []Finding{problem(canonicalRoot, "cannot open project: %v", err)}
	}
	defer func() { _ = root.Close() }()
	_, findings := scan(root)
	return findings
}

func scan(root *os.Root) ([]string, []Finding) {
	skills, err := openDirectory(root, canonicalRoot, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []Finding{problem(canonicalRoot, "cannot access canonical skills: %v", err)}
	}
	defer func() { _ = skills.Close() }()

	entries, err := fs.ReadDir(skills.FS(), ".")
	if err != nil {
		return nil, []Finding{problem(canonicalRoot, "cannot list canonical skills: %v", err)}
	}
	var names []string
	var findings []Finding
	for _, entry := range entries {
		if !entry.IsDir() && (entry.Type()&os.ModeSymlink == 0 || entry.Name() == "README.md") {
			continue
		}
		errorsFound, advisories := inspectBundle(skills, entry.Name())
		skillPath := path.Join(canonicalRoot, entry.Name(), "SKILL.md")
		for _, message := range errorsFound {
			findings = append(findings, problem(skillPath, "%s", message))
		}
		for _, message := range advisories {
			findings = append(findings, Finding{Path: skillPath, Message: message, Advisory: true})
		}
		if len(errorsFound) == 0 {
			names = append(names, entry.Name())
		}
	}
	return names, findings
}

func inspectBundle(skills *os.Root, name string) (issues, advisories []string) {
	bundle, err := openChildDirectory(skills, name, false)
	if err != nil {
		return []string{fmt.Sprintf("cannot access bundle: %v", err)}, nil
	}
	defer func() { _ = bundle.Close() }()

	// List the entry to require exact casing on case-insensitive filesystems.
	entries, err := fs.ReadDir(bundle.FS(), ".")
	if err != nil {
		return []string{fmt.Sprintf("cannot list bundle: %v", err)}, nil
	}
	for _, entry := range entries {
		if entry.Name() != "SKILL.md" {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return []string{fmt.Sprintf("cannot inspect SKILL.md: %v", err)}, nil
		}
		data, err := readInstructions(bundle, info)
		if err != nil {
			return []string{err.Error()}, nil
		}
		return validateFormat(data, name)
	}
	return []string{"missing required SKILL.md"}, nil
}

func readInstructions(bundle *os.Root, info os.FileInfo) ([]byte, error) {
	if !info.Mode().IsRegular() {
		return nil, errors.New("SKILL.md must be a regular file")
	}
	file, err := bundle.Open("SKILL.md")
	if err != nil {
		return nil, fmt.Errorf("cannot open SKILL.md: %w", err)
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, errors.New("SKILL.md changed during access")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("cannot read SKILL.md: %w", err)
	}
	return data, nil
}

func problem(path, format string, args ...any) Finding {
	return Finding{Path: path, Message: fmt.Sprintf(format, args...)}
}
