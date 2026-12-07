package protocol

type CallToolResult struct {
	Content []any `json:"content"`
	IsError bool  `json:"isError"`
}
