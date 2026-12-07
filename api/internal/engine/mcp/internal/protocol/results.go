package protocol

func Initialize(
	name string,
	version string,
	instructions string,
) InitializeResult {
	return InitializeResult{
		ProtocolVersion: Version,
		Capabilities:    map[string]any{"tools": map[string]any{"listChanged": true}},
		ServerInfo:      ServerInfo{Name: name, Version: version},
		Instructions:    instructions,
	}
}

func ToolSuccess(
	text string,
	images []Image,
) CallToolResult {
	content := []any{TextContent{Type: "text", Text: text}}
	for _, img := range images {
		content = append(content, ImageContent{Type: "image", Data: img.Data, MIMEType: img.MIMEType})
	}
	return CallToolResult{Content: content}
}

func ToolFailure(message string) CallToolResult {
	return CallToolResult{
		Content: []any{TextContent{Type: "text", Text: message}},
		IsError: true,
	}
}
