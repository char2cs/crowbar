package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestExtensionRoutes_InstallEnableDisableAndRemove(t *testing.T) {
	d := testkit.NewDaemon(t)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/extensions", `{"path":"ext@1"}`)
	require.Equal(t, []model.Extension{{ID: "ext", Desired: "enabled", Version: "1"}}, d.Store.State.Extensions)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/extensions", `{"path":"ext@2"}`)
	require.Equal(t, "2", d.Store.State.Extensions[0].Version)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/extensions/ext/disable", "")
	require.Equal(t, "disabled", d.Store.State.Extensions[0].Desired)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/extensions/ext/enable", "")
	listed := testkit.Data[struct {
		Extensions []model.Extension `json:"extensions"`
	}](t, testkit.Call(t, routes(d), http.MethodGet, "/v1/extensions", ""))
	require.Equal(t, "enabled", listed.Extensions[0].Desired)

	testkit.Call(t, routes(d), http.MethodDelete, "/v1/extensions/ext", "")
	require.Empty(t, d.Store.State.Extensions)
}

func TestExtensionRoutes_RemoveDetachesTheirFolders(t *testing.T) {
	d := testkit.NewDaemon(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s", Folders: []model.Folder{model.ExtensionFolder("ext", "s"), {ID: "other"}}}}

	testkit.Call(t, routes(d), http.MethodDelete, "/v1/extensions/ext", "")

	require.True(t, d.Store.State.Spaces[0].Folders[0].Detached)
	require.False(t, d.Store.State.Spaces[0].Folders[1].Detached)
}
