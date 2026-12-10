package applicationcard

import (
	"regexp"
	"strings"
)

var fenceStart = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
var titleLine = regexp.MustCompile(`^ {0,3}#[\t ]+`)
var setextLine = regexp.MustCompile(`^ {0,3}(=+|-+)[\t ]*$`)
var blockStart = regexp.MustCompile(`^(#{1,6}([\t ]|$)|>|[-*+]([\t ]|$)|[0-9]{1,9}[.)][\t ]+|(-\s*){3,}$|(\*\s*){3,}$|(_\s*){3,}$)`)

// markdownLines masks front matter, comments and fenced or indented code,
// preserving line numbers for the opening scan and table-shape check.
func markdownLines(readme string) ([]string, bool) {
	lines := strings.Split(readme, "\n")
	var fence string
	var comment bool
	var rawEnd string
	var htmlBlock bool
	frontMatter := false
	if strings.TrimSpace(lines[0]) == "---" {
		for _, line := range lines[1:] {
			trimmed := strings.TrimSpace(line)
			if trimmed == "---" || trimmed == "..." {
				frontMatter = true
				break
			}
		}
	}
	if frontMatter {
		lines[0] = ""
	}
	for i := range lines {
		line := strings.TrimSuffix(lines[i], "\r")
		trimmed := strings.TrimSpace(line)
		switch {
		case i > 0 && frontMatter:
			frontMatter = trimmed != "---" && trimmed != "..."
			lines[i] = ""
		case fence != "":
			if match := fenceStart.FindStringSubmatch(line); match != nil && strings.HasPrefix(match[1], fence) && strings.TrimSpace(match[2]) == "" {
				fence = ""
			}
			lines[i] = ""
		case comment:
			comment = !strings.Contains(trimmed, "-->")
			lines[i] = ""
		case rawEnd != "":
			if strings.Contains(strings.ToLower(trimmed), rawEnd) {
				rawEnd = ""
			}
			lines[i] = ""
		case htmlBlock:
			htmlBlock = trimmed != ""
			lines[i] = ""
		case strings.HasPrefix(trimmed, "<!--"):
			comment = !strings.Contains(trimmed, "-->")
			lines[i] = ""
		case strings.HasPrefix(line, "\t"), strings.HasPrefix(line, "    "):
			lines[i] = ""
		default:
			if match := fenceStart.FindStringSubmatch(line); match != nil {
				fence = match[1]
				lines[i] = ""
			} else if end := rawOpeningEnd(trimmed); end != "" {
				if !strings.Contains(strings.ToLower(trimmed), end) {
					rawEnd = end
				}
				lines[i] = ""
			} else if inlineHTMLIdentity(trimmed) {
				lines[i] = ""
			} else if ordinaryHTMLBlock(trimmed) {
				htmlBlock = true
				lines[i] = ""
			}
		}
	}
	return lines, fence != "" || comment || rawEnd != ""
}

func rawOpeningEnd(line string) string {
	line = strings.ToLower(line)
	switch {
	case htmlOpening(line, "pre"):
		return "</pre>"
	case htmlOpening(line, "script"):
		return "</script>"
	case htmlOpening(line, "style"):
		return "</style>"
	case htmlOpening(line, "textarea"):
		return "</textarea>"
	default:
		return ""
	}
}

// A linked logo on one line is an inline identity, even when its closing
// tag is directly followed by a Markdown title on the next line.
func inlineHTMLIdentity(line string) bool {
	line = strings.ToLower(line)
	return (htmlOpening(line, "a") && strings.HasSuffix(line, "</a>")) ||
		(htmlOpening(line, "picture") && strings.HasSuffix(line, "</picture>"))
}

// Ordinary HTML blocks end at a blank line. A closing tag on an earlier
// line does not end the Markdown block.
func ordinaryHTMLBlock(line string) bool {
	line = strings.ToLower(line)
	if closing, found := strings.CutPrefix(line, "</"); found {
		line = "<" + closing
	}
	for _, tag := range []string{"a", "picture", "h1", "p", "div", "table", "details"} {
		if htmlOpening(line, tag) {
			return true
		}
	}
	return false
}

func htmlOpening(line, tag string) bool {
	rest, found := strings.CutPrefix(line, "<"+tag)
	return found && (strings.HasPrefix(rest, ">") || strings.HasPrefix(rest, " "))
}

// openingIndex finds the first short prose block after the identity, front
// matter, and badges. If there is no description, insert before the first
// ordinary section. Refuse ambiguous or unclosed opening markup.
func openingIndex(readme string) (int, bool) {
	visible, unclosed := markdownLines(readme)
	lines := strings.SplitAfter(readme, "\n")
	offset := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(visible[i])
		switch {
		case trimmed == "", titleLine.MatchString(visible[i]), isReadmeBadge(trimmed), setextLine.MatchString(visible[i]):
			offset += len(line)
		case i+1 < len(visible) && setextLine.MatchString(visible[i+1]):
			offset += len(line)
		case blockStart.MatchString(trimmed), strings.HasPrefix(trimmed, "|"):
			return offset, true
		case strings.HasPrefix(trimmed, "<"):
			return 0, false
		default:
			for j := i; j < len(lines); j++ {
				part := strings.TrimSpace(visible[j])
				if part == "" || blockStart.MatchString(part) || strings.HasPrefix(part, "|") || isReadmeBadge(part) || setextLine.MatchString(part) {
					break
				}
				offset += len(lines[j])
			}
			return offset, true
		}
	}
	// A card appended to an unclosed block would not render as a table.
	return offset, !unclosed
}

func isReadmeBadge(line string) bool {
	return strings.HasPrefix(line, "[![") || strings.HasPrefix(line, "![") ||
		(htmlOpening(strings.ToLower(line), "img") && strings.HasSuffix(line, ">"))
}
