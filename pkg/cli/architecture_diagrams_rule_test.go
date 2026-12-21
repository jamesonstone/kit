package cli

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchitectureDiagramsRuleAndGoldenSVG(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "references", "rules", "architecture-diagrams.md")
	ruleset, err := parseRulesetFile(path)
	if err != nil {
		t.Fatalf("parseRulesetFile() error = %v", err)
	}
	if issues := validateRulesetDocument(ruleset, "architecture-diagrams"); len(issues) > 0 {
		t.Fatalf("architecture-diagrams ruleset issues = %#v", issues)
	}
	if ruleset.Metadata.RegistryScope != rulesetRegistryScopeDownstream {
		t.Fatalf("registry_scope = %q, want downstream", ruleset.Metadata.RegistryScope)
	}
	if ruleset.Metadata.ReadPolicyDefault != "conditional" {
		t.Fatalf("read_policy_default = %q, want conditional", ruleset.Metadata.ReadPolicyDefault)
	}
	for _, marker := range []string{
		"## Anti-Patterns",
		"## Verification",
		"## Examples",
		"viewBox: [0, 0, 920, 400]",
		"stroke-dashoffset",
		"offset-path",
		"animateMotion",
		"prefers-reduced-motion: reduce",
		"(phase - 1) * 0.35s",
		"waypoints",
		"fromSide",
		"bidirectional",
		"GitHub Markdown strips",
		"corresponds 1:1 to a graph",
		`cx="0" cy="0"`,
		"marker-start",
	} {
		if !strings.Contains(ruleset.Body, marker) {
			t.Errorf("rule missing %q", marker)
		}
	}

	svg := goldenArchitectureSVG(t, ruleset.Body)
	assertGoldenArchitectureSVG(t, svg)
}

func goldenArchitectureSVG(t *testing.T, body string) string {
	t.Helper()
	const fence = "```svg\n"
	start := strings.Index(body, fence)
	if start < 0 {
		t.Fatal("golden example is missing a svg fence")
	}
	rest := body[start+len(fence):]
	end := strings.Index(rest, "\n```")
	if end < 0 {
		t.Fatal("golden example svg fence is not closed")
	}
	return rest[:end]
}

func assertGoldenArchitectureSVG(t *testing.T, svg string) {
	t.Helper()
	var root struct {
		XMLName xml.Name `xml:"svg"`
		ViewBox string   `xml:"viewBox,attr"`
		Title   string   `xml:"title"`
		Desc    string   `xml:"desc"`
	}
	if err := xml.Unmarshal([]byte(svg), &root); err != nil {
		t.Fatalf("golden SVG is not valid XML: %v", err)
	}
	if root.ViewBox != "0 0 920 400" {
		t.Fatalf("viewBox = %q", root.ViewBox)
	}
	if root.Title == "" || root.Desc == "" {
		t.Fatal("golden SVG needs title and desc")
	}
	for _, marker := range []string{
		`rx="10"`,
		`marker-end="url(#oi-arrow-sync)"`,
		`id="oi-path-request"`,
		`id="oi-path-partner-call"`,
		`cx="0" cy="0"`,
		`stroke-dasharray: 7 9`,
		`@keyframes oi-march`,
		`offset-path: path(`,
		`animation-delay: 1.75s`,
		`aria-hidden="true"`,
		`@media (prefers-reduced-motion: reduce)`,
		`.oi-packet { display: none; animation: none; }`,
		`font-size="13"`,
		`font-size="10"`,
		`fill="#FFFFFF"`,
		`#1D4ED8`,
		`#B45309`,
		`#047857`,
		`#6D28D9`,
	} {
		if !strings.Contains(svg, marker) {
			t.Errorf("golden SVG missing %q", marker)
		}
	}
	if strings.Contains(svg, "force") {
		t.Error("golden SVG must keep a fixed layout")
	}
}

func TestArchitectureDiagramsRuleFileExists(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", rulesetTarget("architecture-diagrams"))); err != nil {
		t.Fatal(err)
	}
}
