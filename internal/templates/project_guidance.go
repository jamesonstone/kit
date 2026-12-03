package templates

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"path/filepath"
	"strings"
)

const DesignPath = "DESIGN.md"
const SecurityPath = "SECURITY.md"

// Design contains the canonical, project-customizable design defaults.
//
//go:embed design.md
var Design string

// Security contains engineering defaults and project-owned reporting placeholders.
//
//go:embed security.md
var Security string

// historicalProjectGuidanceHashes records exact sha256 digests of previously
// shipped Kit project-guidance defaults so reconcile can upgrade unmodified
// prior defaults without touching customized files.
var historicalProjectGuidanceHashes = map[string][]string{
	DesignPath: {
		// initial prose-only DESIGN.md shipped in Kit v3 (spec 0095).
		"sha256:7744800713dd0616135a46bd2333ccd77cd7820031743103748ed219ec33e6eb",
	},
}

// ProjectGuidance returns the canonical defaults for a supported root document.
func ProjectGuidance(path string) (string, bool) {
	switch filepath.ToSlash(path) {
	case DesignPath:
		return Design, true
	case SecurityPath:
		return Security, true
	default:
		return "", false
	}
}

// IsShippedProjectGuidance reports whether content is an exact Kit-owned
// project-guidance default from the current or an earlier release.
func IsShippedProjectGuidance(path, content string) bool {
	normalized := filepath.ToSlash(path)
	canonical, ok := ProjectGuidance(normalized)
	if !ok {
		return false
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if content == strings.ReplaceAll(canonical, "\r\n", "\n") {
		return true
	}
	sum := sha256.Sum256([]byte(content))
	digest := "sha256:" + hex.EncodeToString(sum[:])
	for _, known := range historicalProjectGuidanceHashes[normalized] {
		if digest == known {
			return true
		}
	}
	return false
}
