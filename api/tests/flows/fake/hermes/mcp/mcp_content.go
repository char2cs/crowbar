package mcp

type mcpContent struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}
