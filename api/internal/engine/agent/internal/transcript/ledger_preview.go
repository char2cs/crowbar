package transcript

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

func previewedFields(kind Kind) []string {
	switch string(kind) {
	case string(KindToolCall):
		return []string{"diff", "output"}
	case string(KindTurnEnded):
		return []string{"diff"}
	case string(KindReasoning):
		return []string{"text"}
	case string(KindSubagent):
		return []string{"result"}
	}
	return nil
}

func PreviewKinds() []Kind {
	return []Kind{KindReasoning, KindSubagent, KindToolCall, KindTurnEnded}
}

func Preview(
	r Row,
	limit int,
) Row {
	fields := previewedFields(r.Kind)
	if len(fields) == 0 || len(r.Body) <= limit {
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

func cutText(
	text string,
	limit int,
) string {
	text = text[:limit]
	for !utf8.ValidString(text) {
		text = text[:len(text)-1]
	}
	if i := strings.LastIndexByte(text, '\n'); i >= 0 {
		return text[:i+1]
	}
	return text
}
