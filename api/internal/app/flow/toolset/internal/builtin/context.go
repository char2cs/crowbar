package builtin

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func listFolders() mcp.Tool {
	return mcp.Tool{
		Name: "list_folders",
		Description: "List the folders this chat can see — itself and its children, " +
			"or the whole repo or project depending on where it runs — each with its chats.",
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{},
			"additionalProperties":false
		}`),
	}
}

func getChatLog() mcp.Tool {
	return mcp.Tool{
		Name: "get_chat_log",
		Description: "Read the conversation of another chat you can see — a chat this one is threaded under, " +
			"or any other chat in reach. This chat's OWN threads are not readable. " +
			"A chat the user mentioned in a message here, written as [name](chats/id), is readable wherever it is. " +
			"Get other chat ids from list_folders.",
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"chatId":{"type":"string","description":"The chat to read: an id from list_folders, or the id in a mention."},
				"offset":{"type":"integer","minimum":0,"description":"How many of the newest turns to skip, paging BACKWARDS into older history. Defaults to 0, the latest turn; the reply says what to pass next."},
				"limit":{"type":"integer","minimum":1,"description":"How many turns to return. Defaults to 20, capped at 50."}
			},
			"required":["chatId"],
			"additionalProperties":false
		}`),
	}
}
