package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jamesonstone/kit/v3/internal/document"
	"github.com/jamesonstone/kit/v3/internal/templates"
)

const (
	rulesetKind                    = "ruleset"
	rulesetDirRelPath              = "docs/references/rules"
	rulesetReferenceType           = "ruleset"
	rulesetReferenceIDPrefix       = "ruleset-"
	defaultRulesetReadPolicy       = document.ReferenceReadPolicyConditional
	rulesetReferenceStatus         = document.ReferenceStatusActive
	frontendRulesetAppliesTo       = "frontend"
	frontendProfileReferenceMarker = "frontend-profile"
)

var (
	rulesAddCopy        bool
	rulesAddEditor      string
	rulesAddEvidence    bool
	rulesAddForce       bool
	rulesAddInline      bool
	rulesAddMust        bool
	rulesAddOutputOnly  bool
	rulesAddSkip        bool
	rulesAddCustom      bool
	rulesAddConditional bool
	rulesAddUseVim      bool
	rulesLinkReadPolicy string
	rulesetSlugPattern  = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	rulesetSectionRe    = regexp.MustCompile(`(?m)^##\s+(.+)$`)
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage durable repo-local rulesets",
	Long: `Import, preview, create, and list durable repo-local rulesets.

Rulesets live under docs/references/rules/ and are loaded through feature
front matter references. They are not inlined into always-loaded instruction
files or prompt bodies by default.`,
}

var rulesAddCmd = &cobra.Command{
	Use:   "add [slug]",
	Short: "Import or create a durable repo-local ruleset",
	Long: `Import or create a durable repo-local ruleset.

Without a slug, opens the registry selector so users can import available
rules shipped with this Kit binary or toggle existing registry rules active
and inactive.

With a slug argument, installs the rule of that name shipped with this Kit
binary (for example llms-txt), or creates a custom ruleset when Kit ships
none.
Use --custom without a slug for the interactive custom ruleset builder; it asks
for the ruleset name, loading policy, applicability, and rule context, then
opens $EDITOR for the context by default, falls back to a vim-compatible editor
when $EDITOR is unset, and copies an agent optimization prompt after the
ruleset is saved.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runRulesAdd,
}

var rulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List durable repo-local rulesets",
	Args:  cobra.NoArgs,
	RunE:  runRulesList,
}

var rulesViewCmd = &cobra.Command{
	Use:   "view <slug>",
	Short: "View a local or registry ruleset before adding it",
	Args:  cobra.ExactArgs(1),
	RunE:  runRulesView,
}

type rulesetMetadata struct {
	Kind              string   `yaml:"kind"`
	Slug              string   `yaml:"slug"`
	Description       string   `yaml:"description"`
	Status            string   `yaml:"status"`
	AppliesTo         []string `yaml:"applies_to"`
	ReadPolicyDefault string   `yaml:"read_policy_default"`
	RegistryScope     string   `yaml:"registry_scope"`
}

type rulesetDocument struct {
	Path      string
	Body      string
	Metadata  rulesetMetadata
	Sections  map[string]string
	ParseErr  error
	LineHints []string
}

type rulesetAddInput struct {
	Name              string
	Slug              string
	AppliesTo         []string
	ReadPolicyDefault string
	Context           string
}

func init() {
	addFreeTextInputFlags(rulesAddCmd, &rulesAddUseVim, &rulesAddEditor)
	addInlineTextInputFlag(rulesAddCmd, &rulesAddInline)
	rulesAddCmd.Flags().BoolVar(&rulesAddCopy, "copy", false, "copy optimization prompt to clipboard even with --output-only")
	rulesAddCmd.Flags().BoolVar(&rulesAddEvidence, "evidence", false, "set read_policy_default to evidence")
	rulesAddCmd.Flags().BoolVar(&rulesAddForce, "force", false, "overwrite an existing ruleset file")
	rulesAddCmd.Flags().BoolVar(&rulesAddMust, "must", false, "set read_policy_default to must")
	rulesAddCmd.Flags().BoolVar(&rulesAddOutputOnly, "output-only", false, "output optimization prompt text instead of copying it to the clipboard")
	rulesAddCmd.Flags().BoolVar(&rulesAddSkip, "skip", false, "set read_policy_default to skip")
	rulesAddCmd.Flags().BoolVar(&rulesAddCustom, "custom", false, "open the interactive custom ruleset builder instead of the registry selector")
	rulesAddCmd.Flags().BoolVar(&rulesAddConditional, "conditional", false, "set read_policy_default to conditional")

	rulesCmd.AddCommand(rulesAddCmd)
	rulesCmd.AddCommand(rulesListCmd)
	rulesCmd.AddCommand(rulesViewCmd)
	rootCmd.AddCommand(rulesCmd)
}

func runRulesAdd(cmd *cobra.Command, args []string) error {
	project, err := findCommandProject(true)
	if err != nil {
		return err
	}
	projectRoot := project.artifactRoot

	readPolicyDefault, policyExplicit, err := selectedRulesetReadPolicy()
	if err != nil {
		return err
	}
	if rulesAddInline && (rulesAddUseVim || rulesAddEditor != "") {
		return fmt.Errorf("--inline cannot be used with --vim or --editor")
	}

	if len(args) == 0 {
		if !rulesAddCustom && !rulesAddCopy && !rulesAddOutputOnly && !rulesAddUseVim && rulesAddEditor == "" && !rulesAddInline && !policyExplicit {
			return runRulesAddRegistrySelector(cmd, project)
		}
		return runRulesAddInteractive(cmd, project, readPolicyDefault, policyExplicit)
	}

	if rulesAddCustom {
		return fmt.Errorf("--custom requires interactive `kit rules add` with no slug")
	}
	if rulesAddCopy || rulesAddOutputOnly || rulesAddUseVim || rulesAddEditor != "" || rulesAddInline {
		return fmt.Errorf("--copy, --output-only, --vim, --editor, and --inline require interactive `kit rules add` with no slug")
	}

	slug := strings.TrimSpace(args[0])
	if err := validateRulesetSlug(slug); err != nil {
		return err
	}

	release, err := lockProfileArtifactMutation(cmd.Context(), project.profile)
	if err != nil {
		return err
	}
	defer release()

	if installed, err := installShippedRuleset(cmd, projectRoot, slug); err != nil || installed {
		return err
	}

	input := rulesetAddInput{
		Name:              slug,
		Slug:              slug,
		AppliesTo:         defaultRulesetAppliesTo(slug),
		ReadPolicyDefault: readPolicyDefault,
	}
	_, err = createRuleset(projectRoot, input)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created ruleset %s at %s\n", slug, rulesetTarget(slug))
	return err
}

func runRulesAddInteractive(cmd *cobra.Command, project commandProject, readPolicyDefault string, policyExplicit bool) error {
	projectRoot := project.artifactRoot
	inputCfg := newFreeTextInputConfig(rulesAddUseVim, rulesAddEditor, rulesAddInline, true)
	input, err := promptRulesetAddInputs(projectRoot, inputCfg, readPolicyDefault, policyExplicit)
	if err != nil {
		return err
	}

	release, err := lockProfileArtifactMutation(cmd.Context(), project.profile)
	if err != nil {
		return err
	}
	path, err := createRuleset(projectRoot, input)
	release()
	if err != nil {
		return err
	}

	if !rulesAddOutputOnly {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Created ruleset %s at %s\n", input.Slug, rulesetTarget(input.Slug))
	}

	prompt := buildRulesetOptimizationPrompt(projectRoot, path, input)
	if err := outputPromptWithClipboardDefault(prompt, rulesAddOutputOnly, rulesAddCopy); err != nil {
		return err
	}

	return nil
}

func createRuleset(projectRoot string, input rulesetAddInput) (string, error) {
	path := rulesetPath(projectRoot, input.Slug)
	if document.Exists(path) && !rulesAddForce {
		return "", fmt.Errorf("ruleset %q already exists at %s; use --force to overwrite", input.Slug, rulesetTarget(input.Slug))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", fmt.Errorf("failed to create ruleset directory: %w", err)
	}
	content := templates.BuildRulesetWithOptions(templates.RulesetOptions{
		Slug:              input.Slug,
		AppliesTo:         input.AppliesTo,
		ReadPolicyDefault: input.ReadPolicyDefault,
		Context:           input.Context,
	})
	if err := document.Write(path, content); err != nil {
		return "", fmt.Errorf("failed to write ruleset %q: %w", input.Slug, err)
	}
	return path, nil
}

func runRulesList(cmd *cobra.Command, args []string) error {
	project, err := findCommandProject(false)
	if err != nil {
		return err
	}
	projectRoot := project.artifactRoot
	rulesets, err := listRulesets(projectRoot)
	if err != nil {
		return err
	}
	if len(rulesets) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No rulesets found.")
		return err
	}
	cfg, err := project.load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	return printRulesetList(cmd.OutOrStdout(), projectRoot, cfg, rulesets)
}

// installShippedRuleset installs a rule embedded in this binary by slug and
// records it as managed. It reports false when no shipped rule has the slug.
func installShippedRuleset(cmd *cobra.Command, projectRoot, slug string) (bool, error) {
	registry, err := rulesetRegistryFetcher(cmd.Context())
	if err != nil {
		return false, err
	}
	for _, item := range registry {
		if item.Slug != slug {
			continue
		}
		if document.Exists(rulesetPath(projectRoot, slug)) && !rulesAddForce {
			return true, fmt.Errorf("%s already exists; use --force to replace it with the shipped version", rulesetTarget(slug))
		}
		entry := registrySelectorEntry{Registry: item, DesiredActive: true}
		if _, err := applyRegistryRulesetSelection(projectRoot, []registrySelectorEntry{entry}); err != nil {
			return true, err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "Installed Kit rule %s at %s\n", slug, rulesetTarget(slug))
		return true, err
	}
	if replacement, ok := retiredRulesets[slug]; ok {
		return true, fmt.Errorf("rule %s was retired; replaced by %s", slug, replacement)
	}
	return false, nil
}
