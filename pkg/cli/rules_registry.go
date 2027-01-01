package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jamesonstone/kit/v3/internal/document"
	"github.com/spf13/cobra"
)

const (
	rulesetRegistryScopeDownstream   = "downstream"
	rulesetRegistryScopeOptional     = "optional"
	inactiveRulesetStatus            = document.ReferenceStatusOptional
	registryArtifactStateManaged     = "managed"
	registryArtifactStateLocalCustom = "local-custom"
	registryArtifactStateConflict    = "conflict"

	registrySelectorDefaultTableWidth = 118
	registrySelectorMinimumTableWidth = 88
	registrySelectorMinimumSlugWidth  = 18
	registrySelectorMaximumSlugWidth  = 30
	registrySelectorMinimumDescWidth  = 22
)

type rulesetRegistryFetchFunc func(context.Context) ([]registryRuleset, error)

var rulesetRegistryFetcher rulesetRegistryFetchFunc = embeddedRulesetRegistry

type registryRuleset struct {
	Slug           string
	Content        string
	Metadata       rulesetMetadata
	NormalizedHash string
}

type registrySelectorEntry struct {
	Registry      registryRuleset
	Local         *rulesetDocument
	LocalContent  string
	Installed     bool
	Modified      bool
	CurrentActive bool
	DesiredActive bool
	Touched       bool
	RegistryState string
}

type registrySelectorSummary struct {
	Imported    int
	Activated   int
	Deactivated int
	Unchanged   int
}

func runRulesAddRegistrySelector(cmd *cobra.Command, project commandProject) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	registry, err := rulesetRegistryFetcher(ctx)
	if err != nil {
		return err
	}
	if len(registry) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No registry rulesets found.")
		return err
	}

	projectRoot := project.artifactRoot
	release, err := lockProfileArtifactMutation(cmd.Context(), project.profile)
	if err != nil {
		return err
	}
	entries, err := buildRegistrySelectorEntries(projectRoot, registry)
	release()
	if err != nil {
		return err
	}
	if err := selectRegistryRulesets(cmd.InOrStdin(), cmd.OutOrStdout(), entries); err != nil {
		return err
	}

	release, err = lockProfileArtifactMutation(cmd.Context(), project.profile)
	if err != nil {
		return err
	}
	defer release()
	if project.profile != nil {
		// A concurrent reconcile can refresh a rule while the prompt is open.
		// Apply the user's selections to fresh content and registry state.
		current, err := buildRegistrySelectorEntries(projectRoot, registry)
		if err != nil {
			return err
		}
		for i, selected := range entries {
			if selected.DesiredActive != selected.CurrentActive {
				current[i].DesiredActive = selected.DesiredActive
			}
		}
		entries = current
	}
	summary, err := applyRegistryRulesetSelection(projectRoot, entries)
	if err != nil {
		return err
	}
	return printRegistryRulesetSummary(cmd.OutOrStdout(), summary)
}

func rulesetRegistrySourceDescription() string {
	return "rules embedded in Kit " + Version
}

func rulesetRegistryRulesetURL(slug string) string {
	return "Kit " + Version + " embedded rule " + rulesetTarget(slug)
}

func ensureTrailingNewline(content string) string {
	if strings.HasSuffix(content, "\n") {
		return content
	}
	return content + "\n"
}
