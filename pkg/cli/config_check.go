package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/jamesonstone/kit/v3/internal/config"
)

var configCheckJSON bool

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Inspect and repair Kit project configuration",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var configCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate .kit.yaml and offer safe inline repairs",
	Args:  cobra.NoArgs,
	RunE:  runConfigCheck,
}

type configCheckReport struct {
	SchemaVersion        int                `json:"schema_version"`
	CurrentSchemaVersion int                `json:"current_schema_version"`
	SchemaState          config.SchemaState `json:"schema_state"`
	Valid                bool               `json:"valid"`
	Shell                string             `json:"shell"`
	AWS                  configCheckAWS     `json:"aws"`
	Findings             []config.Finding   `json:"findings"`
}

type configCheckAWS struct {
	Configured bool   `json:"configured"`
	Enabled    bool   `json:"enabled"`
	Profile    string `json:"profile,omitempty"`
	AccountID  string `json:"account_id,omitempty"`
	Region     string `json:"region,omitempty"`
}

type configRemediationOptions struct {
	Interactive bool
	SkipAWS     bool
	Input       io.Reader
	Output      io.Writer
}

func init() {
	configCheckCmd.Flags().BoolVar(&configCheckJSON, "json", false, "emit a machine-readable validation report without prompting or writing")
	configCmd.AddCommand(configCheckCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigCheck(cmd *cobra.Command, args []string) error {
	project, err := findCommandProject(false)
	if err != nil {
		return err
	}
	projectRoot := project.artifactRoot
	interactive := !configCheckJSON && commandHasInteractiveTerminal(cmd)
	if interactive && project.profile != nil {
		release, err := lockProfileArtifactMutation(cmd.Context(), project.profile)
		if err != nil {
			return err
		}
		defer release()
	}
	cfg, inspection, err := config.LoadWithInspection(projectRoot)
	if err != nil {
		return err
	}

	if interactive && inspection.SchemaState != config.SchemaStateNewer {
		changed, err := remediateCommandProjectConfig(cmd, project, cfg, inspection)
		if err != nil {
			return err
		}
		if changed {
			cfg, inspection, err = config.LoadWithInspection(projectRoot)
			if err != nil {
				return err
			}
		}
	}

	if project.profile != nil && inspection.SchemaState != config.SchemaStateNewer && !inspection.HasErrors() {
		findings, err := applyProfileConfig(project.profile, cfg)
		if err != nil {
			return err
		}
		inspection.Findings = append(inspection.Findings, findings...)
	}
	inspection.Findings = append(inspection.Findings, config.GlobalConfigLocationWarnings()...)
	report := buildConfigCheckReport(cfg, inspection)
	if configCheckJSON {
		if err := outputJSON(cmd.OutOrStdout(), report); err != nil {
			return err
		}
	} else {
		printConfigCheckReport(cmd.OutOrStdout(), report)
	}
	if !report.Valid {
		return newCLIExitError(errors.New("configuration validation failed"), 1, true)
	}
	return nil
}

func remediateCommandProjectConfig(cmd *cobra.Command, project commandProject, cfg *config.Config, inspection config.Inspection) (bool, error) {
	opts := configRemediationOptions{Interactive: true, Input: cmd.InOrStdin(), Output: cmd.OutOrStdout()}
	if project.profile != nil {
		source, err := sourceProfileConfig(project.profile)
		if err != nil {
			return false, err
		}
		opts.SkipAWS = source != nil && source.AWS != nil
	}
	return remediateProjectConfig(project.artifactRoot, cfg, inspection, opts)
}

func buildConfigCheckReport(cfg *config.Config, inspection config.Inspection) configCheckReport {
	aws := configCheckAWS{}
	shell := "user"
	if cfg != nil {
		shell = cfg.Shell.Source()
	}
	findings := inspection.Findings
	if findings == nil {
		findings = []config.Finding{}
	}
	if cfg != nil && cfg.AWS != nil {
		aws.Configured = true
		aws.Enabled = cfg.AWS.IsEnabled()
		aws.Profile = cfg.AWS.Profile
		aws.AccountID = cfg.AWS.AccountID
		aws.Region = cfg.AWS.Region
	}
	return configCheckReport{
		SchemaVersion:        inspection.SchemaVersion,
		CurrentSchemaVersion: inspection.CurrentSchemaVersion,
		SchemaState:          inspection.SchemaState,
		Valid:                inspection.SchemaState == config.SchemaStateCurrent && !inspection.HasErrors(),
		Shell:                shell,
		AWS:                  aws,
		Findings:             findings,
	}
}

func printConfigCheckReport(out io.Writer, report configCheckReport) {
	_, _ = fmt.Fprintln(out, "🔎 Checking .kit.yaml...")
	_, _ = fmt.Fprintf(out, "  Schema: %s (configured=%d current=%d)\n", report.SchemaState, report.SchemaVersion, report.CurrentSchemaVersion)
	if report.Shell == "command" {
		_, _ = fmt.Fprintln(out, "  Shell: configured command prefix (resolved by execution host)")
	} else {
		_, _ = fmt.Fprintln(out, "  Shell: user environment (interactive login, resolved by execution host)")
	}
	switch {
	case !report.AWS.Configured:
		_, _ = fmt.Fprintln(out, "  AWS: not configured")
	case !report.AWS.Enabled:
		_, _ = fmt.Fprintln(out, "  AWS: disabled")
	default:
		_, _ = fmt.Fprintf(out, "  AWS: profile=%s account=%s region=%s\n", report.AWS.Profile, report.AWS.AccountID, report.AWS.Region)
	}
	for _, finding := range report.Findings {
		_, _ = fmt.Fprintf(out, "  - [%s] %s: %s\n", finding.Severity, finding.Field, finding.Message)
	}
	if report.Valid {
		_, _ = fmt.Fprintln(out, "  ✅ Configuration is current and valid.")
	}
}

func commandHasInteractiveTerminal(cmd *cobra.Command) bool {
	return streamsHaveInteractiveTerminal(cmd.InOrStdin(), cmd.OutOrStdout())
}

func streamsHaveInteractiveTerminal(in io.Reader, out io.Writer) bool {
	inFile, ok := in.(*os.File)
	return ok && term.IsTerminal(int(inFile.Fd())) && terminalWriterCheck(out)
}
