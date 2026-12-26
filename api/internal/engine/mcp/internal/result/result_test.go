package result_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/image"
	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/result"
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
			got := result.Initialize("crw_git", "1", tc.instructions)
			require.Equal(t, result.Version, got.ProtocolVersion)
			require.Equal(t, map[string]any{"tools": map[string]any{"listChanged": true}}, got.Capabilities)
			require.Equal(t, result.ServerInfo{Name: "crw_git", Version: "1"}, got.ServerInfo)
			require.Equal(t, tc.instructions, got.Instructions)
		})
	}
}

func TestToolSuccess(t *testing.T) {
	cases := []struct {
		name   string
		images []image.Image
		want   []any
	}{
		{
			name: "text only",
			want: []any{call.Text{Type: "text", Text: "ok"}},
		},
		{
			name:   "text then images",
			images: []image.Image{{MIMEType: "image/png", Data: "iVBOR"}},
			want: []any{
				call.Text{Type: "text", Text: "ok"},
				image.Content{Type: "image", Data: "iVBOR", MIMEType: "image/png"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := result.ToolSuccess("ok", tc.images)
			require.False(t, got.IsError)
			require.Equal(t, tc.want, got.Content)
		})
	}
}

func TestToolFailure(t *testing.T) {
	got := result.ToolFailure("boom")
	require.True(t, got.IsError)
	require.Equal(t, []any{call.Text{Type: "text", Text: "boom"}}, got.Content)
}
