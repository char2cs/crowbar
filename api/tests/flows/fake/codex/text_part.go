package codex

import (
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

type textPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func promptOf(
	parts []textPart,
) string {
	index := slices.IndexFunc(parts, func(part textPart) bool {
		return part.Type == wire.ContentText
	})
	if index < 0 {
		return ""
	}
	return parts[index].Text
}
