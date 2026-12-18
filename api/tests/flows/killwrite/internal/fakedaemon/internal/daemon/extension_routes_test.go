package daemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

func TestExtensionRoutes_InstallEnableDisableAndRemove(t *testing.T) {
	d := newDaemon(t)

	call(t, d, http.MethodPost, "/v1/extensions", `{"path":"ext@1"}`)
	require.Equal(t, []world.FakeExtension{{ID: "ext", Desired: desiredEnabled, Version: "1"}}, d.Store.state.Extensions)

	call(t, d, http.MethodPost, "/v1/extensions", `{"path":"ext@2"}`)
	require.Equal(t, "2", d.Store.state.Extensions[0].Version)

	call(t, d, http.MethodPost, "/v1/extensions/ext/disable", "")
	require.Equal(t, desiredDisabled, d.Store.state.Extensions[0].Desired)

	call(t, d, http.MethodPost, "/v1/extensions/ext/enable", "")
	listed := data[struct {
		Extensions []world.FakeExtension `json:"extensions"`
	}](t, call(t, d, http.MethodGet, "/v1/extensions", ""))
	require.Equal(t, desiredEnabled, listed.Extensions[0].Desired)

	call(t, d, http.MethodDelete, "/v1/extensions/ext", "")
	require.Empty(t, d.Store.state.Extensions)
}

func TestExtensionRoutes_RemoveDetachesTheirFolders(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "s", Folders: []world.FakeFolder{world.ExtensionFolder("ext", "s"), {ID: "other"}}}}

	call(t, d, http.MethodDelete, "/v1/extensions/ext", "")

	require.True(t, d.Store.state.Spaces[0].Folders[0].Detached)
	require.False(t, d.Store.state.Spaces[0].Folders[1].Detached)
}
