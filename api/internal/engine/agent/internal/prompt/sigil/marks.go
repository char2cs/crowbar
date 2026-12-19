package sigil

import (
	"regexp"
	"slices"
	"strings"
)

type Marks struct {
	leadingRef *regexp.Regexp
}

func NewMarks() *Marks {
	return &Marks{
		leadingRef: regexp.MustCompile(`^!?\[[^\]\n]*\]\(chats/([^/\s)]+)/attachments/[^/)\s]+\)`),
	}
}

func (m *Marks) Guard(
	chars []string,
	escape string,
	threadID string,
	text string,
) string {
	declared := len(chars) > 0 && escape != ""
	if !declared || text == "" {
		return text
	}
	if !m.needsEscape(chars, threadID, text) {
		return text
	}
	return escape + text
}

func (m *Marks) Strip(
	chars []string,
	escape string,
	threadID string,
	text string,
) string {
	declared := len(chars) > 0 && escape != ""
	if !declared || !strings.HasPrefix(text, escape) {
		return text
	}
	rest := strings.TrimPrefix(text, escape)
	if !m.needsEscape(chars, threadID, rest) {
		return text
	}
	return rest
}

func (m *Marks) needsEscape(
	chars []string,
	threadID string,
	text string,
) bool {
	opensWithSigil := slices.ContainsFunc(chars, func(char string) bool {
		return strings.HasPrefix(text, char)
	})
	return opensWithSigil && m.leadsWithOwnRef(threadID, text)
}

func (m *Marks) leadsWithOwnRef(
	threadID string,
	text string,
) bool {
	match := m.leadingRef.FindStringSubmatch(text)
	return match != nil && match[1] == threadID
}
