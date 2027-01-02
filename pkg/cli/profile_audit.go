package cli

import (
	"fmt"
	"path/filepath"

	"github.com/jamesonstone/kit/v3/internal/config"
	"github.com/jamesonstone/kit/v3/internal/document"
	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/jamesonstone/kit/v3/internal/templates"
)

// A profile has local guidance and specs. Source checkout files such as the
// workflow and pull request templates remain under the repository's policy.
func auditProfileScaffold(root string) []reconcileFinding {
	path := filepath.Join(root, filepath.FromSlash(templates.SOPGuidePath))
	if document.Exists(path) {
		return nil
	}
	return []reconcileFinding{newFinding(reconcileSeverityWarning, path,
		"missing Kit profile SOP directory guide", "run kit reconcile to restore the guide inside Kit storage")}
}

// Source-owned skill policies are validation inputs only. Profile reconcile
// does not create links or scaffolds in the source checkout.
func auditTrackedSourceAgentSkills(root string) ([]reconcileFinding, error) {
	if !config.Exists(root) {
		return nil, nil
	}
	out, err := runGit(root, "ls-files", "-z", "--", config.ConfigFileName)
	if err != nil {
		return nil, fmt.Errorf("inspect tracked source configuration: %w", err)
	}
	if out == "" {
		return nil, nil
	}
	source, err := sourceProfileConfig(&projectprofile.Profile{SourceRoot: root})
	if err != nil {
		return nil, err
	}
	if source == nil || !source.AgentSkills.IsEnabled() {
		return nil, nil
	}
	return auditAgentSkills(root), nil
}
