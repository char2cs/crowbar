package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoreChat_SetChatTitle(t *testing.T) {
	tool := coreTool(t, "set_chat_title")

	assert.Equal(t,
		"Set this chat's title. Call once, early, with a concise 2-5 word Title-Case summary of the task.",
		tool.Description)
	assert.JSONEq(t,
		`{"type":"object","properties":{"title":{"type":"string","description":"Concise 2-5 word Title-Case title."}},"required":["title"],"additionalProperties":false}`,
		string(tool.InputSchema))
}
