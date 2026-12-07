package toolset

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func setChatTitle() mcp.Tool {
	return mcp.Tool{
		Name:        "set_chat_title",
		Description: "Set this chat's title. Call once, early, with a concise 2-5 word Title-Case summary of the task.",
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{"title":{"type":"string","description":"Concise 2-5 word Title-Case title."}},
			"required":["title"],
			"additionalProperties":false
		}`),
	}
}
