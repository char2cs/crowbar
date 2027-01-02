package builtin_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoreContext(t *testing.T) {
	tests := []struct {
		tool        string
		description string
		schema      string
	}{
		{
			tool:        "list_folders",
			description: "List the folders this chat can see — itself and its children, or the whole repo or project depending on where it runs — each with its chats.",
			schema:      `{"type":"object","properties":{},"additionalProperties":false}`,
		},
		{
			tool: "get_chat_log",
			description: "Read the conversation of another chat you can see — a chat this one is threaded under, " +
				"or any other chat in reach. This chat's OWN threads are not readable. " +
				"A chat the user mentioned in a message here, written as [name](chats/id), is readable wherever it is. " +
				"Get other chat ids from list_folders.",
			schema: `{"type":"object","properties":{"chatId":{"type":"string","description":"The chat to read: an id from list_folders, or the id in a mention."},"offset":{"type":"integer","minimum":0,"description":"How many of the newest turns to skip, paging BACKWARDS into older history. Defaults to 0, the latest turn; the reply says what to pass next."},"limit":{"type":"integer","minimum":1,"description":"How many turns to return. Defaults to 20, capped at 50."}},"required":["chatId"],"additionalProperties":false}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.tool, func(t *testing.T) {
			tool := coreTool(t, tc.tool)

			assert.Equal(t, tc.description, tool.Description)
			assert.JSONEq(t, tc.schema, string(tool.InputSchema))
		})
	}
}
