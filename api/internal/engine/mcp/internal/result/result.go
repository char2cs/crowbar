package result

import (
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/image"
)

func Initialize(
	name string,
	version string,
	instructions string,
) Initialization {
	return Initialization{
		ProtocolVersion: Version,
		Capabilities:    map[string]any{"tools": map[string]any{"listChanged": true}},
		ServerInfo:      ServerInfo{Name: name, Version: version},
		Instructions:    instructions,
	}
}

func ToolSuccess(
	text string,
	attached []image.Image,
) call.Result {
	content := []any{call.Text{Type: "text", Text: text}}
	for _, img := range attached {
		content = append(content, image.Content{Type: "image", Data: img.Data, MIMEType: img.MIMEType})
	}
	return call.Result{Content: content}
}

func ToolFailure(message string) call.Result {
	return call.Result{
		Content: []any{call.Text{Type: "text", Text: message}},
		IsError: true,
	}
}
