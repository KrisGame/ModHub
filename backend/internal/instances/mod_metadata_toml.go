package instances

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	forgeModsHeader      = regexp.MustCompile("^\\[\\[\\s*(mods|\"mods\"|'mods')\\s*\\]\\]\\s*(#.*)?$")
	tomlBasicString      = regexp.MustCompile("^\"(?:[^\"\\\\\\r\\n]|\\\\.)*\"")
	tomlMultilineSpacing = regexp.MustCompile("\\\\[ \t]*\n[ \t\n]*")
)

// readForgeModMetadata reads display fields from the first [[mods]] table.
// Dependency tables and other keys do not supply metadata for the JAR itself.
func readForgeModMetadata(data []byte) jarModMetadata {
	var metadata jarModMetadata
	inMod := false
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "[") {
			if inMod {
				break
			}
			inMod = forgeModsHeader.MatchString(line)
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			if inMod {
				return jarModMetadata{}
			}
			continue
		}
		key = strings.TrimSpace(key)
		if len(key) >= 2 && (key[0] == '"' || key[0] == '\'') && key[0] == key[len(key)-1] {
			key = key[1 : len(key)-1]
		}
		value = strings.TrimSpace(value)
		// Consume multiline values even for fields we do not display.
		parsed, ok := readTomlModString(value, lines, &i)
		if !inMod {
			continue
		}
		switch key {
		case "modId", "displayName", "version", "description", "authors", "logoFile":
			if !ok {
				return jarModMetadata{}
			}
		default:
			continue
		}
		switch key {
		case "modId":
			metadata.id = parsed
		case "displayName":
			metadata.name = parsed
		case "version":
			metadata.version = parsed
		case "description":
			metadata.description = parsed
		case "authors":
			metadata.authors = strings.Split(parsed, ",")
		case "logoFile":
			metadata.iconPaths = []string{parsed}
		}
	}
	return metadata
}

func readTomlModString(value string, lines []string, lineIndex *int) (string, bool) {
	if strings.HasPrefix(value, "'''") || strings.HasPrefix(value, "\"\"\"") {
		return readTomlMultilineModString(value, lines, lineIndex)
	}
	if strings.HasPrefix(value, "'") {
		end := strings.IndexByte(value[1:], '\'') + 1
		if end > 0 && tomlModStringTail(value[end+1:]) {
			return value[1:end], true
		}
	}
	if quoted := tomlBasicString.FindString(value); quoted != "" && tomlModStringTail(value[len(quoted):]) {
		decoded, err := strconv.Unquote(quoted)
		return decoded, err == nil
	}
	return "", false
}

func readTomlMultilineModString(value string, lines []string, lineIndex *int) (string, bool) {
	delimiter := value[:3]
	value = value[3:]
	var content strings.Builder
	for {
		for offset := 0; offset < len(value); {
			end := strings.Index(value[offset:], delimiter)
			if end == -1 {
				break
			}
			end += offset
			if delimiter == "\"\"\"" {
				start := end
				for start > 0 && value[start-1] == '\\' {
					start--
				}
				if (end-start)%2 != 0 {
					offset = end + 1
					continue
				}
			}
			tail := end + len(delimiter)
			for tail < len(value) && tail-end < 5 && value[tail] == delimiter[0] {
				tail++
			}
			if !tomlModStringTail(value[tail:]) {
				return "", false
			}
			content.WriteString(value[:tail-3])
			if delimiter == "'''" {
				return strings.TrimPrefix(content.String(), "\n"), true
			}
			return decodeTomlMultilineModString(strings.TrimPrefix(content.String(), "\n"))
		}
		content.WriteString(value)
		*lineIndex += 1
		if *lineIndex == len(lines) {
			return "", false
		}
		content.WriteByte('\n')
		value = lines[*lineIndex]
	}
}

func decodeTomlMultilineModString(value string) (string, bool) {
	value = tomlMultilineSpacing.ReplaceAllString(value, "")
	var quoted strings.Builder
	quoted.WriteByte('"')
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\':
			quoted.WriteByte('\\')
			i++
			if i == len(value) {
				return "", false
			}
			quoted.WriteByte(value[i])
		case '\n':
			quoted.WriteString("\\n")
		case '"':
			quoted.WriteString("\\\"")
		default:
			quoted.WriteByte(value[i])
		}
	}
	quoted.WriteByte('"')
	decoded, err := strconv.Unquote(quoted.String())
	return decoded, err == nil
}

func tomlModStringTail(value string) bool {
	value = strings.TrimSpace(value)
	return value == "" || strings.HasPrefix(value, "#")
}

func readJarImplementationVersion(data []byte) string {
	var version strings.Builder
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if line == "" {
			break
		}
		if version.Len() != 0 {
			if !strings.HasPrefix(line, " ") {
				break
			}
			version.WriteString(line[1:])
			continue
		}
		key, value, found := strings.Cut(line, ": ")
		if found && strings.EqualFold(key, "Implementation-Version") {
			version.WriteString(value)
		}
	}
	return strings.TrimSpace(version.String())
}
