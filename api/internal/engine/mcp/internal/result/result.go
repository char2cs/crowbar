package result

import (
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/image"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
)

func Initialize(
	name string,
	version string,
	instructions string,
) protocol.InitializeResult {
	return protocol.InitializeResult{
		ProtocolVersion: protocol.Version,
		Capabilities:    map[string]any{"tools": map[string]any{"listChanged": true}},
		ServerInfo:      protocol.ServerInfo{Name: name, Version: version},
		Instructions:    instructions,
	}
}

func ToolSuccess(
	text string,
	attached []image.Image,
) protocol.CallToolResult {
	content := []any{protocol.TextContent{Type: "text", Text: text}}
	for _, img := range attached {
		content = append(content, image.Content{Type: "image", Data: img.Data, MIMEType: img.MIMEType})
	}
	return protocol.CallToolResult{Content: content}
}

func ToolFailure(message string) protocol.CallToolResult {
	return protocol.CallToolResult{
		Content: []any{protocol.TextContent{Type: "text", Text: message}},
		IsError: true,
	}
}
