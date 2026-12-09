package discovery

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxLabelRunes      = 256
	maxDescriptionByte = 2 << 10
	maxInsertTextByte  = 512
	maxSourceRunes     = 256
	maxIDBytes         = 512
	maxWarnings        = 64
	maxWarningBytes    = 512
	drivePrefixLen     = 2
	pathSeparators     = `/\`
	replacedPath       = "${1}[path]"
)

func redact(value string) string {
	value = replaceMatches(value, `(^|[\s(])(/(?:[^/\s),;]+/)+[^\s),;]+)`, replacedPath)
	value = replaceMatches(value, `(^|[\s(])(~/(?:[^/\s),;]+/)*[^\s),;]+)`, replacedPath)
	value = replaceMatches(value, `(?i)(^|[\s(])([a-z]:\\(?:[^\\\s),;]+\\)+[^\s),;]+)`, replacedPath)
	value = replaceMatches(value, `(?i)\b(bearer\s+)[a-z0-9._~+/=-]{8,}`, "${1}[redacted]")
	value = replaceMatches(value, `(?i)\b(api[_-]?key|token|secret|password)\s*[:=]\s*[^\s,;]+`, "${1}=[redacted]")
	return replaceMatches(value, `\bsk-[a-zA-Z0-9_-]{8,}`, "[redacted]")
}

func replaceMatches(
	value string,
	pattern string,
	replacement string,
) string {
	return regexp.MustCompile(pattern).ReplaceAllString(value, replacement)
}

func normalizeSource(value string) string {
	trimmed := strings.TrimSpace(stripComposerControls(value))
	empty := trimmed == ""
	pathLike := strings.ContainsAny(trimmed, pathSeparators) || strings.HasPrefix(trimmed, "~")
	unusable := empty || pathLike
	if unusable || hasDrivePrefix(trimmed) {
		return ""
	}
	return redact(trimmed)
}

func hasDrivePrefix(value string) bool {
	if len(value) < drivePrefixLen {
		return false
	}
	return unicode.IsLetter(rune(value[0])) && value[1] == ':'
}

func stripControls(value string) string {
	return strings.Map(func(r rune) rune {
		keepsWhitespace := r == '\n' || r == '\t'
		if unicode.IsControl(r) && !keepsWhitespace {
			return -1
		}
		return r
	}, value)
}

func stripComposerControls(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
}

func truncateRunes(
	value string,
	limit int,
) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func truncateBytes(
	value string,
	limit int,
) string {
	if len(value) <= limit {
		return value
	}
	value = value[:limit]
	for !utf8.ValidString(value) {
		value = value[:len(value)-1]
	}
	return value
}

func mergeWarnings(
	existing []string,
	additions ...string,
) []string {
	seen := make(map[string]struct{}, len(existing)+len(additions))
	for _, w := range existing {
		seen[w] = struct{}{}
	}
	for _, w := range additions {
		w = truncateBytes(stripComposerControls(redact(w)), maxWarningBytes)
		if w == "" {
			continue
		}
		if _, exists := seen[w]; exists {
			continue
		}
		if len(existing) >= maxWarnings {
			break
		}
		seen[w] = struct{}{}
		existing = append(existing, w)
	}
	return existing
}
