package codex

import "slices"

type textPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func promptOf(
	parts []textPart,
) string {
	index := slices.IndexFunc(parts, func(part textPart) bool {
		return part.Type == contentText
	})
	if index < 0 {
		return ""
	}
	return parts[index].Text
}
