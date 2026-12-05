package templates

import (
	"regexp"
	"strings"
)

const (
	workLedgerNoteBegin = "<!-- BEGIN KIT-MANAGED WORK LEDGER -->"
	workLedgerNoteEnd   = "<!-- END KIT-MANAGED WORK LEDGER -->"
)

var legacyWorkLedgerNote = regexp.MustCompile(
	"^(?:\\r?\\n){2}" + workLedgerNoteBegin + "\\r?\\n" +
		"Provider [^\\r\\n]+\\. Workspace [^\\r\\n]+\\. Project \\x60[^\\x60]+\\x60[^\\r\\n]+" +
		"\\. Kit stores no credentials and does not call the ledger API\\.\\r?\\n" +
		workLedgerNoteEnd + "\\r?\\n",
)

// RemoveWorkLedgerNote removes the released note immediately after the managed
// contract. Matching the rendered format leaves project examples and incomplete
// markers alone.
func RemoveWorkLedgerNote(content string) string {
	start := strings.Index(content, UniversalContractEndMarker)
	if start < 0 {
		return content
	}
	start += len(UniversalContractEndMarker)
	match := legacyWorkLedgerNote.FindStringIndex(content[start:])
	if match == nil {
		return content
	}
	return content[:start] + content[start+match[1]:]
}
