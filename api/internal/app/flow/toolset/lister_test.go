package toolset_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessmcp "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

var (
	_ agentport.Servers         = (*toolset.Lister)(nil)
	_ accessmcp.DispatchServers = (*toolset.Lister)(nil)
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

func served(
	id string,
) (
	extension toolset.Extension,
) {
	return toolset.Extension{
		ID:      id,
		Enabled: true,
		Granted: true,
		Tools:   []tool.Tool{{Name: "tool_" + id}},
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

	tests := []struct {
		name       string
		providerID string
		registry   fakeRegistry
		want       []string
		wantErr    error
	}{
		{
			name: "core alone",
			want: []string{"crw"},
		},
		{
			name:     "enabled granted extensions in registry order",
			registry: fakeRegistry{extensions: []toolset.Extension{served("git"), off, ungranted, toolless, served("docs")}},
			want:     []string{"crw", "crw_git", "crw_docs"},
		},
		{
			name:       "claude keeps every extension",
			providerID: "claude",
			registry:   fakeRegistry{extensions: numbered(20)},
			want:       append([]string{"crw"}, serverNames(numbered(20))...),
		},
		{
			name:       "hermes keeps core plus the first fifteen",
			providerID: "hermes",
			registry:   fakeRegistry{extensions: numbered(20)},
			want:       append([]string{"crw"}, serverNames(numbered(15))...),
		},
		{
			name:     "registry failure",
			registry: fakeRegistry{err: registryErr},
			wantErr:  registryErr,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lister := toolset.New(tc.registry)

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
		want     []string
		wantErr  error
	}{
		{
			name:     "extension tools",
			server:   "crw_git",
			registry: registry,
			want:     []string{"tool_git"},
		},
		{
			name:     "disabled extension is empty",
			server:   "crw_off",
			registry: registry,
		},
		{
			name:     "ungranted extension is empty",
			server:   "crw_ungranted",
			registry: registry,
		},
		{
			name:     "uninstalled extension is empty",
			server:   "crw_gone",
			registry: registry,
		},
		{
			name:     "unrelated server",
			server:   "crowbar",
			registry: registry,
			wantErr:  toolset.ErrUnknownServer,
		},
		{
			name:     "bare prefix",
			server:   "crw_",
			registry: registry,
			wantErr:  toolset.ErrUnknownServer,
		},
		{
			name:     "registry failure",
			server:   "crw_git",
			registry: fakeRegistry{err: registryErr},
			wantErr:  registryErr,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lister := toolset.New(tc.registry)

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
	tools, err := toolset.New(fakeRegistry{}).Tools(t.Context(), "claude", toolset.CoreServer)
	require.NoError(t, err)
	index := slices.IndexFunc(tools, func(candidate mcp.Tool) bool { return candidate.Name == name })
	require.GreaterOrEqual(t, index, 0, name)
	return tools[index]
}
