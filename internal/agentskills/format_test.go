package agentskills

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestValidateFormatAcceptsPortableInstructions(t *testing.T) {
	tests := []struct {
		name      string
		directory string
		fields    string
	}{
		{
			name:      "minimal",
			directory: "a",
			fields:    "name: a\ndescription: x",
		},
		{
			name:      "standard optional fields",
			directory: "review-api",
			fields: "name: review-api\n" +
				"description: Review APIs.\n" +
				"license: MIT\n" +
				"allowed-tools: Read\n" +
				"compatibility: c\n" +
				"metadata:\n  author: example\n  version: '1.0'",
		},
		{
			name:      "character limits",
			directory: strings.Repeat("é", 64),
			fields: fmt.Sprintf("name: %s\ndescription: %s\ncompatibility: %s",
				strings.Repeat("é", 64), strings.Repeat("界", 1024), strings.Repeat("界", 500)),
		},
		{
			name:      "uncased letters and non-ASCII number",
			directory: "資料-٢",
			fields:    "name: 資料-٢\ndescription: x",
		},
		{
			name:      "quoted numeric name",
			directory: "123",
			fields:    "name: '123'\ndescription: x\nmetadata: {}",
		},
		{
			name:      "CRLF and indented delimiter",
			directory: "review",
			fields:    "name: review\r\ndescription: |\r\n  ---\r\n  Check the spec.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "---\r\n" + tt.fields + "\n---\r\nSee [details](references/guide.md)."
			problems, advisories := validateFormat([]byte(input), tt.directory)
			if len(problems)+len(advisories) != 0 {
				t.Fatalf("unexpected format findings: %v, %v", problems, advisories)
			}
		})
	}
}

func TestValidateFormatRejectsInvalidFrontmatter(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"missing opening delimiter", "# Instructions", "must start with"},
		{"opening marker with text", "--- name: review\n---\nInstructions", "must start with"},
		{"missing closing delimiter", "---\nname: review\ndescription: x", "must end with"},
		{"closing marker with text", "---\nname: review\n---body\nInstructions", "must end with"},
		{"missing body", "---\nname: review\ndescription: x\n---", "Markdown instructions"},
		{"blank body", "---\nname: review\ndescription: x\n---\n\t", "Markdown instructions"},
		{"malformed YAML", formatTestBundle("name: [review"), "malformed YAML"},
		{"non-mapping", formatTestBundle("- review"), "must be a YAML mapping"},
		{"duplicate field", formatTestBundle("name: review\n'name': review\ndescription: x"), "duplicate YAML key \"name\""},
		{"duplicate metadata key", formatTestBundle("name: review\ndescription: x\nmetadata:\n  x: a\n  x: b"), "duplicate YAML key \"x\""},
		{"duplicate nested extension key", formatTestBundle("name: review\ndescription: x\nhost:\n  - x: a\n    x: b"), "duplicate YAML key \"x\""},
		{"normalized duplicate key", formatTestBundle("name: review\ndescription: x\nhost:\n  0x4: a\n  4: b"), "duplicate YAML key"},
		{"YAML merge", formatTestBundle("name: review\ndescription: x\nhost: &config\n  active: true\nsettings:\n  <<: *config"), "without YAML merges"},
		{"nonstring field name", formatTestBundle("name: review\ndescription: x\n1: host"), "field names must be strings"},
		{"invalid UTF-8", formatTestBundle("name: review\ndescription: \xff"), "valid UTF-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems, _ := validateFormat([]byte(tt.input), "review")
			if len(problems) != 1 || !strings.Contains(problems[0], tt.want) {
				t.Fatalf("got problems %q, want one containing %q", problems, tt.want)
			}
		})
	}
}

func TestValidateFormatRejectsInvalidFields(t *testing.T) {
	tests := []struct {
		name      string
		directory string
		fields    string
		want      string
	}{
		{"missing name", "review", "description: x", "name must be a string"},
		{"empty name", "review", "name: ''\ndescription: x", "name must be a string"},
		{"numeric name", "123", "name: 123\ndescription: x", "name must be a string"},
		{"long name", strings.Repeat("é", 65), "name: " + strings.Repeat("é", 65) + "\ndescription: x", "1–64 characters"},
		{"directory mismatch", "api", "name: review\ndescription: x", "match the skill directory"},
		{"literal directory match", "ｒｅｖｉｅｗ", "name: review\ndescription: x", "match the skill directory"},
		{"leading hyphen", "-review", "name: -review\ndescription: x", "start or end"},
		{"trailing hyphen", "review-", "name: review-\ndescription: x", "start or end"},
		{"double hyphen", "review--api", "name: review--api\ndescription: x", "consecutive hyphens"},
		{"uppercase", "Review", "name: Review\ndescription: x", "lowercase letters"},
		{"titlecase", "ǅ", "name: ǅ\ndescription: x", "lowercase letters"},
		{"underscore", "review_api", "name: review_api\ndescription: x", "lowercase letters"},
		{"spaces", " review ", "name: ' review '\ndescription: x", "lowercase letters"},
		{"missing description", "review", "name: review", "description must be a nonblank string"},
		{"blank description", "review", "name: review\ndescription: ' \t '", "description must be a nonblank string"},
		{"boolean description", "review", "name: review\ndescription: false", "description must be a nonblank string"},
		{"long description", "review", "name: review\ndescription: " + strings.Repeat("界", 1025), "1024 characters"},
		{"nonstring license", "review", "name: review\ndescription: x\nlicense: []", "license must be a string"},
		{"nonstring allowed tools", "review", "name: review\ndescription: x\nallowed-tools: null", "allowed-tools must be a string"},
		{"empty compatibility", "review", "name: review\ndescription: x\ncompatibility: ''", "1–500 characters"},
		{"nonstring compatibility", "review", "name: review\ndescription: x\ncompatibility: 10", "1–500 characters"},
		{"long compatibility", "review", "name: review\ndescription: x\ncompatibility: " + strings.Repeat("界", 501), "1–500 characters"},
		{"nonmap metadata", "review", "name: review\ndescription: x\nmetadata: x", "string-to-string"},
		{"nonstring metadata key", "review", "name: review\ndescription: x\nmetadata:\n  1: x", "string-to-string"},
		{"nonstring metadata value", "review", "name: review\ndescription: x\nmetadata:\n  number: 1", "string-to-string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems, advisories := validateFormat([]byte(formatTestBundle(tt.fields)), tt.directory)
			if len(problems) != 1 || !strings.Contains(problems[0], tt.want) {
				t.Errorf("got problems %q, want one containing %q", problems, tt.want)
			}
			if len(advisories) != 0 {
				t.Errorf("unexpected advisories: %q", advisories)
			}
		})
	}
}

func TestValidateFormatReportsExtensionsInStableOrder(t *testing.T) {
	input := formatTestBundle("name: review\ndescription: x\nz-host: true\na-host:\n  - read")
	want := []string{
		`nonstandard frontmatter field "a-host"`,
		`nonstandard frontmatter field "z-host"`,
	}
	for range 16 {
		problems, advisories := validateFormat([]byte(input), "review")
		if len(problems) != 0 || !slices.Equal(advisories, want) {
			t.Fatalf("got problems %q and advisories %q, want no problems and advisories %q", problems, advisories, want)
		}
	}
}

func formatTestBundle(fields string) string {
	return "---\n" + fields + "\n---\nApply the check.\n"
}
