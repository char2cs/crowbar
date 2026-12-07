package protocol_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
)

func TestInitialize(t *testing.T) {
	cases := []struct {
		name         string
		instructions string
	}{
		{name: "without instructions"},
		{name: "with instructions", instructions: "Reads reviews."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := protocol.Initialize("crw_git", "1", tc.instructions)
			require.Equal(t, protocol.Version, got.ProtocolVersion)
			require.Equal(t, map[string]any{"tools": map[string]any{"listChanged": true}}, got.Capabilities)
			require.Equal(t, protocol.ServerInfo{Name: "crw_git", Version: "1"}, got.ServerInfo)
			require.Equal(t, tc.instructions, got.Instructions)
		})
	}
}

func TestToolSuccess(t *testing.T) {
	cases := []struct {
		name   string
		images []protocol.Image
		want   []any
	}{
		{
			name: "text only",
			want: []any{protocol.TextContent{Type: "text", Text: "ok"}},
		},
		{
			name:   "text then images",
			images: []protocol.Image{{MIMEType: "image/png", Data: "iVBOR"}},
			want: []any{
				protocol.TextContent{Type: "text", Text: "ok"},
				protocol.ImageContent{Type: "image", Data: "iVBOR", MIMEType: "image/png"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := protocol.ToolSuccess("ok", tc.images)
			require.False(t, got.IsError)
			require.Equal(t, tc.want, got.Content)
		})
	}
}

func TestToolFailure(t *testing.T) {
	got := protocol.ToolFailure("boom")
	require.True(t, got.IsError)
	require.Equal(t, []any{protocol.TextContent{Type: "text", Text: "boom"}}, got.Content)
}
