package builtin_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/builtin"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func toolNames(
	tools []mcp.Tool,
) (
	names []string,
) {
	for _, held := range tools {
		names = append(names, held.Name)
	}
	return names
}

func coreTool(
	t *testing.T,
	name string,
) (
	found mcp.Tool,
) {
	t.Helper()
	tools := builtin.Tools()
	index := slices.IndexFunc(tools, func(candidate mcp.Tool) bool { return candidate.Name == name })
	require.GreaterOrEqual(t, index, 0, name)
	return tools[index]
}

func TestCoreTools(t *testing.T) {
	tools := builtin.Tools()

	assert.Equal(t, []string{
		"set_chat_title", "list_folders", "get_chat_log",
		"browser_tabs", "browser_screenshot", "browser_resolve",
		"browser_open", "browser_navigate", "browser_back", "browser_forward", "browser_reload",
		"browser_snapshot", "browser_click", "browser_type", "browser_press_key",
		"browser_scroll", "browser_wait", "browser_eval", "browser_close",
	}, toolNames(tools))
	for _, tool := range tools {
		assert.NotEmpty(t, tool.Description, tool.Name)
		assert.True(t, json.Valid(tool.InputSchema), tool.Name)
		assert.NotContains(t, string(tool.InputSchema), "git", tool.Name)
	}
}
