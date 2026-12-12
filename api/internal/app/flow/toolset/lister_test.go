package toolset_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/domain"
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
) (
	extension toolset.Extension,
) {
	return toolset.Extension{
		ID:      id,
		Enabled: true,
		Granted: true,
		Tools:   []domain.Tool{{Name: "tool_" + id}},
	}
}

func numbered(
	count int,
) (
	out []toolset.Extension,
) {
	for i := range count {
		out = append(out, served(fmt.Sprintf("x%02d", i)))
	}
	return out
}

func toolNames(
	tools []mcp.Tool,
) (
	names []string,
) {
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
) (
	names []string,
) {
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
			assert.Equal(t, tc.want, toolNames(got))
		})
	}
}

func coreTool(
	t *testing.T,
	name string,
) (
	tool mcp.Tool,
) {
	t.Helper()
	tools, err := toolset.New(fakeRegistry{}, fakeSwitch{on: true}).Tools(t.Context(), "claude", toolset.CoreServer)
	require.NoError(t, err)
	index := slices.IndexFunc(tools, func(candidate mcp.Tool) bool { return candidate.Name == name })
	require.GreaterOrEqual(t, index, 0, name)
	return tools[index]
}

func TestErrToolsDisabled_Text(t *testing.T) {
	assert.EqualError(t, toolset.ErrToolsDisabled,
		"Crowbar's tools are switched off for this provider (Settings → Providers → Tools); no tool call will be served")
}
