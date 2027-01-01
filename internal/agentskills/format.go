package agentskills

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// validateFormat validates instructions without interpreting their Markdown.
func validateFormat(data []byte, directoryName string) (problems, advisories []string) {
	if !utf8.Valid(data) {
		return []string{"must be valid UTF-8"}, nil
	}
	fields, body, err := parseSkillFrontmatter(string(data))
	if err != nil {
		return []string{err.Error()}, nil
	}
	problems = validateSkillName(fields["name"], directoryName)
	switch description := fields["description"]; {
	case !isSkillString(description) || strings.TrimSpace(description.Value) == "":
		problems = append(problems, "description must be a nonblank string")
	case utf8.RuneCountInString(description.Value) > 1024:
		problems = append(problems, "description must be at most 1024 characters")
	}

	for _, key := range []string{"license", "allowed-tools"} {
		if field := fields[key]; field != nil && !isSkillString(field) {
			problems = append(problems, key+" must be a string")
		}
	}
	if field := fields["compatibility"]; field != nil {
		if !isSkillString(field) || field.Value == "" || utf8.RuneCountInString(field.Value) > 500 {
			problems = append(problems, "compatibility must be a string of 1–500 characters")
		}
	}
	if field := fields["metadata"]; field != nil && !isSkillStringMap(field) {
		problems = append(problems, "metadata must be a string-to-string mapping")
	}
	if strings.TrimSpace(body) == "" {
		problems = append(problems, "must include Markdown instructions after the frontmatter")
	}

	for key := range fields {
		switch key {
		case "name", "description", "license", "allowed-tools", "compatibility", "metadata":
		default:
			advisories = append(advisories, fmt.Sprintf("nonstandard frontmatter field %q", key))
		}
	}
	slices.Sort(advisories)
	return problems, advisories
}

func parseSkillFrontmatter(data string) (map[string]*yaml.Node, string, error) {
	header, body, err := splitSkillFrontmatter(data)
	if err != nil {
		return nil, "", err
	}

	decoder := yaml.NewDecoder(strings.NewReader(header))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil && !errors.Is(err, io.EOF) {
		return nil, "", fmt.Errorf("malformed YAML frontmatter: %w", err)
	}
	if len(document.Content) != 1 ||
		document.Content[0].Kind != yaml.MappingNode ||
		document.Content[0].ShortTag() != "!!map" {
		return nil, "", errors.New("frontmatter must be a YAML mapping")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, "", errors.New("frontmatter must contain a single YAML document")
	}

	mapping := document.Content[0]
	if err := validateSkillMappingKeys(mapping); err != nil {
		return nil, "", err
	}
	fields := make(map[string]*yaml.Node, len(mapping.Content)/2)
	for i := 0; i < len(mapping.Content); i += 2 {
		key := mapping.Content[i]
		if !isSkillString(key) {
			return nil, "", errors.New("frontmatter field names must be strings")
		}
		fields[key.Value] = mapping.Content[i+1]
	}
	return fields, body, nil
}

func splitSkillFrontmatter(data string) (header, body string, err error) {
	opening, rest, hasNewline := strings.Cut(data, "\n")
	if !hasNewline || strings.TrimRight(opening, " \t\r") != "---" {
		return "", "", errors.New("must start with a YAML frontmatter delimiter (---)")
	}
	for offset := 0; ; {
		line, next, found := strings.Cut(rest[offset:], "\n")
		if strings.TrimRight(line, " \t\r") == "---" {
			return rest[:offset], next, nil
		}
		if !found {
			return "", "", errors.New("YAML frontmatter must end with a delimiter (---)")
		}
		offset += len(line) + 1
	}
}

// Decoding a yaml.Node leaves duplicate and merge keys for the caller to check.
func validateSkillMappingKeys(node *yaml.Node) error {
	if node.Kind == yaml.MappingNode {
		type scalarKey struct {
			tag, value string
		}
		seen := make(map[scalarKey]bool, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			tag := key.ShortTag()
			if key.Kind != yaml.ScalarNode || tag == "!!merge" {
				return errors.New("frontmatter mapping keys must be scalars without YAML merges")
			}

			value := key.Value
			if tag != "!!str" {
				var decoded any
				if err := key.Decode(&decoded); err != nil {
					return fmt.Errorf("invalid YAML mapping key on frontmatter line %d: %w", key.Line, err)
				}
				value = fmt.Sprint(decoded)
			}
			identity := scalarKey{tag, value}
			if seen[identity] {
				return fmt.Errorf("duplicate YAML key %q on frontmatter line %d", key.Value, key.Line)
			}
			seen[identity] = true
		}
	}
	for _, child := range node.Content {
		if err := validateSkillMappingKeys(child); err != nil {
			return err
		}
	}
	return nil
}

func validateSkillName(node *yaml.Node, directoryName string) []string {
	if !isSkillString(node) || node.Value == "" || utf8.RuneCountInString(node.Value) > 64 {
		return []string{"name must be a string of 1–64 characters"}
	}
	name := node.Value
	var problems []string
	if name != directoryName {
		problems = append(problems, "name must match the skill directory")
	}
	if strings.IndexFunc(name, func(r rune) bool {
		return r != '-' && (unicode.ToLower(r) != r || (!unicode.IsLetter(r) && !unicode.IsNumber(r)))
	}) >= 0 {
		problems = append(problems, "name may contain only lowercase letters, numbers, and hyphens")
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") || strings.Contains(name, "--") {
		problems = append(problems, "name cannot start or end with a hyphen or contain consecutive hyphens")
	}
	return problems
}

func isSkillString(node *yaml.Node) bool {
	return node != nil && node.Kind == yaml.ScalarNode && node.ShortTag() == "!!str"
}

func isSkillStringMap(node *yaml.Node) bool {
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" {
		return false
	}
	for _, child := range node.Content {
		if !isSkillString(child) {
			return false
		}
	}
	return true
}
