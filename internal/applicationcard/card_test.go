package applicationcard

import (
	"strings"
	"testing"
)

func TestApplicationCardInsertion(t *testing.T) {
	for _, test := range []struct {
		name   string
		before string
		after  string
	}{
		{"Kit banner", "```text\nWIDGET\n\nUseful widget\n```\n\nWidget processes jobs.\n", "\n<!-- badges -->\n\n## Install\n\nRun it.\n"},
		{"CRLF", "# Widget\r\n\r\nWidget processes jobs.\r\n", "\r\n## Install\r\n\r\nRun it.\r\n"},
		{"badges before description", "# Widget\n\n[![CI](image)](link)\n\nWidget processes jobs.\n", "\n## Setup\n"},
		{"front matter and HTML banner", "---\ntitle: Widget\n---\n\n<h1>Widget</h1>\n\nWidget processes jobs.\n", "\n## Setup\n"},
		{"HTML logos", "<a href=\"./\"><img src=\"logo.svg\" alt=\"Widget\"></a>\n<picture>\n<img src=\"another.svg\">\n</picture>\n\n# Widget\n\nWidget processes jobs.\n", "\n## Setup\n"},
		{"inline linked logo without blank separator", "<a href=\"./\"><img src=\"logo.svg\"></a>\n# Widget\nWidget processes jobs.\n", "## Setup\n\nRun the command.\n"},
		{"bare title", "# Widget\n", "\n## Setup\n"},
		{"no final newline", "# Widget\n\nWidget processes jobs.", ""},
		{"empty", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			original := test.before + test.after
			updated := Insert(original)
			if Inspect(updated) != Present {
				t.Fatalf("card is missing or malformed:\n%s", updated)
			}
			if Insert(updated) != updated {
				t.Fatal("inserting again changed the README")
			}
			insert := updated[len(test.before) : len(updated)-len(test.after)]
			if !strings.HasPrefix(updated, test.before) || !strings.HasSuffix(updated, test.after) ||
				!strings.Contains(insert, "| Application card | Repository evidence |") {
				t.Fatalf("README changed outside the expected insertion:\n%s", updated)
			}
			if strings.Contains(original, "\r\n") && strings.Contains(strings.ReplaceAll(updated, "\r\n", ""), "\n") {
				t.Fatal("insertion mixed newline formats")
			}
		})
	}
}

func TestApplicationCardShapeAndOwnership(t *testing.T) {
	card := strings.Join(starterTable(), "\n") + "\n"
	for _, test := range []struct {
		name    string
		readme  string
		status  Status
		changes bool
	}{
		{"typed evidence", strings.Replace(card, unknown, "Accepts A \\| B. [Test](tests/example_test.go)", 1), Present, false},
		{"duplicates", card + "\n" + card, Malformed, false},
		{"prose parsed as a row", card + "This line renders as another row.\n", Malformed, false},
		{"mixed markers are a row", card + "*_*\n", Malformed, false},
		{"next Markdown section", card + "## Setup\n", Present, false},
		{"missing row", strings.Replace(card, "| Validation | "+unknown+" |\n", "", 1), Malformed, false},
		{"four spaces do not close a fence", "# Widget\n\nExample widget.\n\n~~~md\n    ~~~\n" + card + "~~~\n", Missing, true},
		{"three spaces may close a fence", "# Widget\n\n~~~md\nExample\n   ~~~~\n\n" + card, Present, false},
		{"ordinary HTML ends at a blank line", "# Widget\n\n<div>\n\n" + card + "\n</div>\n", Present, false},
		{"raw HTML persists across a blank line", "# Widget\n\nExample widget.\n\n<pre>\n\n" + card + "\n</pre>\n", Missing, true},
		{"hidden in fence", "# Widget\n\nExample widget.\n\n~~~md\n" + card + "~~~\n", Missing, true},
		{"hidden in comment", "# Widget\n\nExample widget.\n\n<!--\n" + card + "-->\n", Missing, true},
		{"unclosed fence", "# Widget\n\n```text\nWidget", Missing, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if status := Inspect(test.readme); status != test.status {
				t.Fatalf("status = %v, want %v", status, test.status)
			}
			if changed := Insert(test.readme) != test.readme; changed != test.changes {
				t.Fatalf("changed = %v, want %v", changed, test.changes)
			}
		})
	}
}
