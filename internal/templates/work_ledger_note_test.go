package templates

import (
	"strings"
	"testing"
)

func TestRemoveWorkLedgerNote(t *testing.T) {
	entry := InstructionEntryFile("AGENTS.md")
	projectGuidance := "## Project rules\n\nKeep this guidance.\n"
	note := workLedgerNoteBegin + "\nProvider `plane`. Workspace `example`. Project `WL`. States: active `Active`, in review `In review`, done `Done`. Owner label: `unset`. The repository owner supplies this target. Follow `delivery` for the lifecycle. Kit stores no credentials and does not call the ledger API.\n" + workLedgerNoteEnd + "\n"
	crlf := func(content string) string { return strings.ReplaceAll(content, "\n", "\r\n") }
	example := "## Example\n\n" + "```md\n" + note + "```\n"
	multilineName := strings.Replace(note, "Project `WL`", "Project `Ledger\n (WL)`", 1)
	incomplete := workLedgerNoteBegin + "\n" + projectGuidance
	for _, scenario := range []struct {
		name, input, want string
	}{
		{"managed note", entry + "\n" + note + "\n\n" + projectGuidance, entry + "\n" + projectGuidance},
		{"multiline display name", entry + "\n" + multilineName + "\n", entry},
		{"managed note at end", entry + "\n" + note + "\n", entry},
		{"no managed note", entry + "\n" + projectGuidance, entry + "\n" + projectGuidance},
		{"incomplete note", entry + "\n" + incomplete, entry + "\n" + incomplete},
		{"unpaired marker before project example", entry + "\n" + incomplete + example, entry + "\n" + incomplete + example},
		{"project example alongside managed note", entry + "\n" + note + "\n\n" + example, entry + "\n" + example},
		{"CRLF", crlf(entry + "\n" + note + "\n\n" + projectGuidance), crlf(entry + "\n" + projectGuidance)},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if got := RemoveWorkLedgerNote(scenario.input); got != scenario.want {
				t.Fatal("managed note removal did not preserve the expected entry bytes")
			}
		})
	}
}
