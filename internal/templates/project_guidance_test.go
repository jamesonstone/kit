package templates

import (
	"strings"
	"testing"
)

func TestCanonicalProjectGuidanceStructure(t *testing.T) {
	design, ok := ProjectGuidance(DesignPath)
	if !ok {
		t.Fatalf("%s missing from ProjectGuidance", DesignPath)
	}
	if !strings.HasPrefix(design, "---\n") {
		t.Fatal("canonical DESIGN.md must start with YAML front matter")
	}
	for _, meta := range []string{"\nversion: ", "\nname: ", "\ndescription: ", "\n---\n"} {
		if !strings.Contains(design, meta) {
			t.Fatalf("canonical DESIGN.md missing front matter field %q", strings.TrimSpace(meta))
		}
	}
	sections := []string{
		"\n## Overview\n",
		"\n## Colors\n",
		"\n## Typography\n",
		"\n## Layout\n",
		"\n## Elevation & Depth\n",
		"\n## Shapes\n",
		"\n## Motion & Micro-interaction\n",
		"\n## Voice & Content Strategy\n",
		"\n## Components\n",
		"\n## Do's and Don'ts\n",
	}
	prev := -1
	for _, section := range sections {
		idx := strings.Index(design, section)
		if idx == -1 {
			t.Fatalf("canonical DESIGN.md missing canonical section %q", strings.TrimSpace(section))
		}
		if idx <= prev {
			t.Fatalf("canonical DESIGN.md section %q is out of canonical order", strings.TrimSpace(section))
		}
		prev = idx
	}
	for _, token := range []string{"```yaml\ncolors:\n", "\n  primary: ", "```yaml\ntypography:\n", "```yaml\nspacing:\n", "```yaml\nrounded:\n", "```yaml\ncomponents:\n"} {
		if !strings.Contains(design, token) {
			t.Fatalf("canonical DESIGN.md missing design token block %q", strings.TrimSpace(token))
		}
	}

	security, ok := ProjectGuidance(SecurityPath)
	if !ok || !strings.HasPrefix(security, "# ") || !strings.Contains(security, "\n## ") {
		t.Fatalf("%s lacks the canonical document structure", SecurityPath)
	}
	if !strings.Contains(Security, "\n## Vulnerability reporting\n") {
		t.Fatal("canonical SECURITY.md lacks vulnerability reporting")
	}
}

func TestIsShippedProjectGuidance(t *testing.T) {
	if !IsShippedProjectGuidance(DesignPath, Design) {
		t.Fatal("canonical DESIGN.md must be recognized as shipped")
	}
	if !IsShippedProjectGuidance(DesignPath, strings.ReplaceAll(Design, "\n", "\r\n")) {
		t.Fatal("CRLF canonical DESIGN.md must be recognized as shipped")
	}
	if !IsShippedProjectGuidance(SecurityPath, Security) {
		t.Fatal("canonical SECURITY.md must be recognized as shipped")
	}
	if IsShippedProjectGuidance(DesignPath, Design+"\nCustom project note.\n") {
		t.Fatal("customized DESIGN.md must not be recognized as shipped")
	}
	if IsShippedProjectGuidance("README.md", Design) {
		t.Fatal("unknown path must not be recognized as shipped")
	}
}
