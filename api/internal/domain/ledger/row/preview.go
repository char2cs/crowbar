package row

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"
)

func previewedFields() map[Kind][]string {
	return map[Kind][]string{
		KindToolCall:      {"diff", "output"},
		KindTurnEnded:     {"diff"},
		KindReasoning:     {"text"},
		KindSubagent:      {"result"},
		KindAssistantText: {"text"},
		KindUserMessage:   {"text", "dispatch"},
	}
}

func PreviewKinds() []Kind {
	return []Kind{KindReasoning, KindSubagent, KindToolCall, KindTurnEnded, KindAssistantText, KindUserMessage}
}

func Preview(
	r Row,
	caps PreviewCaps,
) Row {
	fields, limit := previewedFields()[r.Kind], int(caps.Of(r.Kind))
	if limit <= 0 || len(r.Body) <= limit {
		return r
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(r.Body, &body); err != nil {
		return r
	}
	var trimmed []string
	for _, name := range fields {
		var text string
		if json.Unmarshal(body[name], &text) != nil || len(text) <= limit {
			continue
		}
		cut, err := json.Marshal(cutText(text, limit))
		if err != nil {
			continue
		}
		body[name] = cut
		trimmed = append(trimmed, name)
	}
	if len(trimmed) == 0 {
		return r
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return r
	}
	r.Body, r.Trimmed = raw, trimmed
	return r
}

func endsLine(r rune) bool { return r == '\n' }

func cutText(
	text string,
	limit int,
) string {
	text = text[:limit]
	for !utf8.ValidString(text) {
		text = text[:len(text)-1]
	}
	for _, ends := range []func(rune) bool{endsLine, unicode.IsSpace} {
		if i := strings.LastIndexFunc(text, ends); i >= len(text)/2 {
			_, size := utf8.DecodeRuneInString(text[i:])
			return text[:i+size]
		}
	}
	return text
}
