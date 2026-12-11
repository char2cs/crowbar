package mcp

type coreGetChatLogArguments struct {
	ChatID string `json:"chatId"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}
