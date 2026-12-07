package toolset_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type fakeRegistry struct {
	extensions []toolset.Extension
	err        error
}

func (f fakeRegistry) Extensions(
	context.Context,
) (
	[]toolset.Extension,
	error,
) {
	return f.extensions, f.err
}

type fakeSwitch struct {
	on  bool
	err error
}

func (f fakeSwitch) ToolsOn(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return f.on, f.err
}

func served(
	id string,
) toolset.Extension {
	return toolset.Extension{
		ID:      id,
		Enabled: true,
		Granted: true,
		Tools:   []mcp.Tool{{Name: "tool_" + id}},
	}
}

func numbered(
	count int,
) []toolset.Extension {
	out := make([]toolset.Extension, 0, count)
	for i := range count {
		out = append(out, served(fmt.Sprintf("x%02d", i)))
	}
	return out
}

func toolNames(
	tools []mcp.Tool,
) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}

func TestLister_Names(t *testing.T) {
	off := served("off")
	off.Enabled = false
	ungranted := served("ungranted")
	ungranted.Granted = false
	toolless := served("toolless")
	toolless.Tools = nil
	registryErr := errors.New("registry down")
	switchErr := errors.New("settings down")

	tests := []struct {
		name       string
		providerID string
		registry   fakeRegistry
		switched   fakeSwitch
		want       []string
		wantErr    error
	}{
		{
			name:     "core alone",
			switched: fakeSwitch{on: true},
			want:     []string{"crw"},
		},
		{
			name:     "enabled granted extensions in registry order",
			registry: fakeRegistry{extensions: []toolset.Extension{served("git"), off, ungranted, toolless, served("docs")}},
			switched: fakeSwitch{on: true},
			want:     []string{"crw", "crw_git", "crw_docs"},
		},
		{
			name:       "switch off yields no server",
			providerID: "claude",
			registry:   fakeRegistry{extensions: []toolset.Extension{served("git")}},
			switched:   fakeSwitch{on: false},
		},
		{
			name:       "claude keeps every extension",
			providerID: "claude",
			registry:   fakeRegistry{extensions: numbered(20)},
			switched:   fakeSwitch{on: true},
			want:       append([]string{"crw"}, serverNames(numbered(20))...),
		},
		{
			name:       "hermes keeps core plus the first fifteen",
			providerID: "hermes",
			registry:   fakeRegistry{extensions: numbered(20)},
			switched:   fakeSwitch{on: true},
			want:       append([]string{"crw"}, serverNames(numbered(15))...),
		},
		{
			name:     "registry failure",
			registry: fakeRegistry{err: registryErr},
			switched: fakeSwitch{on: true},
			wantErr:  registryErr,
		},
		{
			name:     "switch failure",
			switched: fakeSwitch{err: switchErr},
			wantErr:  switchErr,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lister := toolset.New(tc.registry, tc.switched)

			got, err := lister.Names(t.Context(), "runner-1", tc.providerID)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func serverNames(
	extensions []toolset.Extension,
) []string {
	names := make([]string, 0, len(extensions))
	for _, extension := range extensions {
		names = append(names, "crw_"+extension.ID)
	}
	return names
}

func TestLister_Tools(t *testing.T) {
	off := served("off")
	off.Enabled = false
	ungranted := served("ungranted")
	ungranted.Granted = false
	registry := fakeRegistry{extensions: []toolset.Extension{served("git"), off, ungranted}}
	registryErr := errors.New("registry down")

	tests := []struct {
		name     string
		server   string
		registry fakeRegistry
		switched fakeSwitch
		want     []string
		wantErr  error
	}{
		{
			name:     "extension tools",
			server:   "crw_git",
			registry: registry,
			switched: fakeSwitch{on: true},
			want:     []string{"tool_git"},
		},
		{
			name:     "disabled extension is empty",
			server:   "crw_off",
			registry: registry,
			switched: fakeSwitch{on: true},
		},
		{
			name:     "ungranted extension is empty",
			server:   "crw_ungranted",
			registry: registry,
			switched: fakeSwitch{on: true},
		},
		{
			name:     "uninstalled extension is empty",
			server:   "crw_gone",
			registry: registry,
			switched: fakeSwitch{on: true},
		},
		{
			name:     "unrelated server",
			server:   "crowbar",
			registry: registry,
			switched: fakeSwitch{on: true},
			wantErr:  toolset.ErrUnknownServer,
		},
		{
			name:     "bare prefix",
			server:   "crw_",
			registry: registry,
			switched: fakeSwitch{on: true},
			wantErr:  toolset.ErrUnknownServer,
		},
		{
			name:     "switch off refuses core",
			server:   "crw",
			registry: registry,
			switched: fakeSwitch{on: false},
			wantErr:  toolset.ErrToolsDisabled,
		},
		{
			name:     "switch off refuses extensions",
			server:   "crw_git",
			registry: registry,
			switched: fakeSwitch{on: false},
			wantErr:  toolset.ErrToolsDisabled,
		},
		{
			name:     "registry failure",
			server:   "crw_git",
			registry: fakeRegistry{err: registryErr},
			switched: fakeSwitch{on: true},
			wantErr:  registryErr,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lister := toolset.New(tc.registry, tc.switched)

			got, err := lister.Tools(t.Context(), "claude", tc.server)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, toolNamesOrNil(got))
		})
	}
}

func toolNamesOrNil(
	tools []mcp.Tool,
) []string {
	if len(tools) == 0 {
		return nil
	}
	return toolNames(tools)
}

func TestLister_ToolsCoreDefinitions(t *testing.T) {
	lister := toolset.New(fakeRegistry{}, fakeSwitch{on: true})

	tools, err := lister.Tools(t.Context(), "claude", "crw")

	require.NoError(t, err)
	assert.Equal(t, []string{
		"set_chat_title", "list_folders", "get_chat_log",
		"browser_tabs", "browser_screenshot", "browser_resolve",
		"browser_open", "browser_navigate", "browser_back", "browser_forward", "browser_reload",
		"browser_snapshot", "browser_click", "browser_type", "browser_press_key",
		"browser_scroll", "browser_wait", "browser_eval", "browser_close",
	}, toolNames(tools))
	assert.NotContains(t, toolNames(tools), "list_workspaces")
	for _, tool := range tools {
		assert.NotEmpty(t, tool.Description, tool.Name)
		assert.True(t, json.Valid(tool.InputSchema), tool.Name)
		assert.NotContains(t, string(tool.InputSchema), "git", tool.Name)
	}
}

func TestLister_ToolsCoreSchemas(t *testing.T) {
	lister := toolset.New(fakeRegistry{}, fakeSwitch{on: true})
	tools, err := lister.Tools(t.Context(), "claude", "crw")
	require.NoError(t, err)

	tests := []struct {
		tool string
		want string
	}{
		{
			tool: "browser_back",
			want: `{"type":"object","properties":{"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."}},"required":[],"additionalProperties":false}`,
		},
		{
			tool: "browser_click",
			want: `{"type":"object","properties":{"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."},"ref":{"type":"string"}},"required":["ref"],"additionalProperties":false}`,
		},
		{
			tool: "browser_open",
			want: `{"type":"object","properties":{"url":{"type":"string","description":"http(s) URL to load."},"newTab":{"type":"boolean","description":"Open an additional tab instead of reusing one."}},"required":[],"additionalProperties":false}`,
		},
		{
			tool: "browser_screenshot",
			want: `{"type":"object","properties":{"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."}},"required":[],"additionalProperties":false}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.tool, func(t *testing.T) {
			index := slices.IndexFunc(tools, func(tool mcp.Tool) bool { return tool.Name == tc.tool })
			require.GreaterOrEqual(t, index, 0)

			assert.Equal(t, tc.want, string(tools[index].InputSchema))
		})
	}
}

func TestErrToolsDisabled_Text(t *testing.T) {
	assert.EqualError(t, toolset.ErrToolsDisabled,
		"Crowbar's tools are switched off for this provider (Settings → Providers → Tools); no tool call will be served")
}
