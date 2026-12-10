// Package applicationcard owns the shape and additive placement of the README card.
package applicationcard

import (
	"regexp"
	"strings"
)

const heading = "Application card"
const evidence = "Repository evidence"
const unknown = "Unknown. Review repository evidence."

var fields = []string{
	"Purpose & scope",
	"Entry points & code map",
	"Critical flows & dependencies",
	"Contracts & invariants",
	"Validation",
}

var divider = regexp.MustCompile(`^:?-{3,}:?$`)

// Status describes the shape of the card, independent of the truth of its contents.
type Status int

const (
	Missing Status = iota
	Malformed
	Present
)

// Inspect recognizes the card by its first column heading. Only visible,
// standalone Markdown rows count, and the card must occur exactly once.
func Inspect(readme string) Status {
	lines, _ := markdownLines(readme)
	status := Missing
	for i, line := range lines {
		cells := tableCells(line)
		if len(cells) == 0 || !strings.EqualFold(cells[0], heading) {
			continue
		}
		if status != Missing || !validTable(lines[i:]) {
			return Malformed
		}
		status = Present
	}
	return status
}

func validTable(lines []string) bool {
	end := 2 + len(fields)
	if len(lines) < end || !matchesRow(lines[0], heading, evidence) {
		return false
	}
	separator := tableCells(lines[1])
	if len(separator) != 2 || !divider.MatchString(separator[0]) || !divider.MatchString(separator[1]) {
		return false
	}
	for i, field := range fields {
		cells := tableCells(lines[i+2])
		if len(cells) != 2 || cells[0] != field || cells[1] == "" {
			return false
		}
	}
	if len(lines) == end {
		return true
	}
	next := strings.TrimSpace(lines[end])
	// GFM treats a following prose line as another row, even without pipes.
	return next == "" || blockStart.MatchString(next)
}

func matchesRow(line, first, second string) bool {
	cells := tableCells(line)
	return len(cells) == 2 && cells[0] == first && cells[1] == second
}

func tableCells(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.Contains(line, "|") {
		return nil
	}
	line = strings.TrimPrefix(line, "|")
	var cells []string
	start := 0
	escaped := false
	for i, char := range line {
		if char == '|' && !escaped {
			cells = append(cells, strings.TrimSpace(line[start:i]))
			start = i + 1
		}
		escaped = char == '\\' && !escaped
	}
	if start < len(line) {
		cells = append(cells, strings.TrimSpace(line[start:]))
	}
	return cells
}

func starterTable() []string {
	rows := []string{"| " + heading + " | " + evidence + " |", "| --- | --- |"}
	for _, field := range fields {
		rows = append(rows, "| "+field+" | "+unknown+" |")
	}
	return rows
}

// AfterLeadingCard moves an insertion point past an already valid card, so
// a new managed badge block does not separate the card from its description.
func AfterLeadingCard(readme string) int {
	lines := strings.SplitAfter(readme, "\n")
	offset := 0
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			offset += len(line)
			continue
		}
		if !validTable(lines[i:]) {
			return 0
		}
		for _, row := range lines[i : i+2+len(fields)] {
			offset += len(row)
		}
		return offset
	}
	return 0
}

// Insert adds only a missing card. It leaves malformed and completed cards
// intact for their owners and preserves each byte of the existing document.
func Insert(readme string) string {
	if Inspect(readme) != Missing {
		return readme
	}
	index, ok := openingIndex(readme)
	if !ok {
		return readme
	}
	eol := "\n"
	if first := strings.IndexByte(readme, '\n'); first > 0 && readme[first-1] == '\r' {
		eol = "\r\n"
	}
	before, after := readme[:index], readme[index:]
	table := strings.Join(starterTable(), eol) + eol
	if before != "" && !strings.HasSuffix(before, eol+eol) {
		if !strings.HasSuffix(before, eol) {
			table = eol + table
		}
		table = eol + table
	}
	if after != "" && !strings.HasPrefix(after, eol) {
		table += eol
	}
	return before + table + after
}
