package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/jamesonstone/kit/v3/internal/agentskills"
	"github.com/jamesonstone/kit/v3/internal/config"
)

const agentSkillsNotePrefix = "Agent Skills: "

func (p *initRefreshPlan) addAgentSkills(root string) {
	if len(p.targets) > 0 || !p.cfg.AgentSkills.IsEnabled() {
		return
	}
	p.changes, p.notes = appendAgentSkillsPlan(root, p.cfg, p.changes, p.notes)
	p.stats = recountInitRefreshStats(p.changes)
}

func appendAgentSkillsPlan(root string, cfg *config.Config, changes []initRefreshFileChange, notes []string) ([]initRefreshFileChange, []string) {
	planned, findings := agentskills.Plan(root, cfg.AgentSkills.LinkRoots, projectGitMetadata(root)...)
	specs, err := filepath.Rel(root, cfg.SpecsPath(root))
	if err != nil || !filepath.IsLocal(specs) || specs == "." {
		specs = ""
	}
	specs = filepath.ToSlash(specs)
	for _, finding := range findings {
		notes = append(notes, agentSkillsNotePrefix+finding.String())
	}
	otherChanges := changes
	for _, skill := range planned {
		if specs != "" && agentskills.Contains(skill.Path, specs) {
			notes = append(notes, fmt.Sprintf("%s%s: overlaps project specs directory %s; skipped", agentSkillsNotePrefix, skill.Path, specs))
			continue
		}
		var conflict string
		for _, change := range otherChanges {
			if change.result != instructionFileSkipped && agentskills.Overlap(skill.Path, change.relativePath) {
				conflict = change.relativePath
				break
			}
		}
		if conflict != "" {
			notes = append(notes, fmt.Sprintf("%s%s: overlaps planned change to %s; skipped", agentSkillsNotePrefix, skill.Path, conflict))
			continue
		}
		content := skill.Content
		if skill.Target != "" {
			content = skill.Target
		}
		change := newInitRefreshFileChange(root, skill.Path, "", content, instructionFileCreated)
		change.skill = &skill
		changes = append(changes, *change)
	}
	return changes, notes
}

// Git metadata can live at a custom path when Git uses a gitfile.
func projectGitMetadata(root string) []string {
	output, err := runGit(root, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	if err != nil {
		return nil // A non-Git project still reserves the conventional .git path.
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	var paths []string
	for _, path := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
		relative, err := filepath.Rel(root, path)
		if err == nil && filepath.IsLocal(relative) {
			paths = append(paths, filepath.ToSlash(relative))
		}
	}
	return paths
}

func auditAgentSkills(root string) []reconcileFinding {
	var findings []reconcileFinding
	for _, skill := range agentskills.Audit(root, projectGitMetadata(root)...) {
		severity := reconcileSeverityError
		update := "correct the canonical Agent Skills bundle"
		if skill.Advisory {
			severity = reconcileSeverityWarning
			update = "keep this field if your agent host uses it"
		}
		finding := newFinding(severity, filepath.Join(root, filepath.FromSlash(skill.Path)), skill.Message, update)
		finding.NonBlocking = skill.Advisory
		findings = append(findings, finding)
	}
	return findings
}

func onlyAgentSkillsNotes(notes []string) []string {
	var selected []string
	for _, note := range notes {
		if strings.HasPrefix(note, agentSkillsNotePrefix) {
			selected = append(selected, note)
		}
	}
	return selected
}

func printAgentSkillsNotes(out io.Writer, notes []string) error {
	for _, note := range onlyAgentSkillsNotes(notes) {
		if _, err := fmt.Fprintln(out, note); err != nil {
			return err
		}
	}
	return nil
}
