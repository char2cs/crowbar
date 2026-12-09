package prompt

import (
	"regexp"
	"slices"
	"strings"
)

type SigilMarks struct {
	leadingRef *regexp.Regexp
}

func NewSigilMarks() *SigilMarks {
	return &SigilMarks{
		leadingRef: regexp.MustCompile(`^!?\[[^\]\n]*\]\(chats/([^/\s)]+)/attachments/[^/)\s]+\)`),
	}
}

func (m *SigilMarks) Guard(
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

func (m *SigilMarks) Strip(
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

func (m *SigilMarks) needsEscape(
	chars []string,
	threadID string,
	text string,
) bool {
	opensWithSigil := slices.ContainsFunc(chars, func(char string) bool {
		return strings.HasPrefix(text, char)
	})
	return opensWithSigil && m.leadsWithOwnRef(threadID, text)
}

func (m *SigilMarks) leadsWithOwnRef(
	threadID string,
	text string,
) bool {
	match := m.leadingRef.FindStringSubmatch(text)
	return match != nil && match[1] == threadID
}
