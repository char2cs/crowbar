package fakedaemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtensionRoutes_InstallEnableDisableAndRemove(t *testing.T) {
	d := newDaemon(t)

	call(t, d, http.MethodPost, "/v1/extensions", `{"path":"ext@1"}`)
	require.Equal(t, []fakeExtension{{ID: "ext", Desired: desiredEnabled, Version: "1"}}, d.store.state.Extensions)

	call(t, d, http.MethodPost, "/v1/extensions", `{"path":"ext@2"}`)
	require.Equal(t, "2", d.store.state.Extensions[0].Version)

	call(t, d, http.MethodPost, "/v1/extensions/ext/disable", "")
	require.Equal(t, desiredDisabled, d.store.state.Extensions[0].Desired)

	call(t, d, http.MethodPost, "/v1/extensions/ext/enable", "")
	listed := data[struct {
		Extensions []fakeExtension `json:"extensions"`
	}](t, call(t, d, http.MethodGet, "/v1/extensions", ""))
	require.Equal(t, desiredEnabled, listed.Extensions[0].Desired)

	call(t, d, http.MethodDelete, "/v1/extensions/ext", "")
	require.Empty(t, d.store.state.Extensions)
}

func TestExtensionRoutes_RemoveDetachesTheirFolders(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Spaces = []*fakeSpace{{ID: "s", Folders: []fakeFolder{extensionFolder("ext", "s"), {ID: "other"}}}}

	call(t, d, http.MethodDelete, "/v1/extensions/ext", "")

	require.True(t, d.store.state.Spaces[0].Folders[0].Detached)
	require.False(t, d.store.state.Spaces[0].Folders[1].Detached)
}
