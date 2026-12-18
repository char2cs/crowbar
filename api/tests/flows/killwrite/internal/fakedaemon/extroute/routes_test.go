package extroute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/daemontest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/extroute"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

func TestExtensionRoutes_InstallEnableDisableAndRemove(t *testing.T) {
	d := daemontest.New(t)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/extensions", `{"path":"ext@1"}`)
	require.Equal(t, []model.Extension{{ID: "ext", Desired: "enabled", Version: "1"}}, d.Store.State.Extensions)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/extensions", `{"path":"ext@2"}`)
	require.Equal(t, "2", d.Store.State.Extensions[0].Version)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/extensions/ext/disable", "")
	require.Equal(t, "disabled", d.Store.State.Extensions[0].Desired)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/extensions/ext/enable", "")
	listed := daemontest.Data[struct {
		Extensions []model.Extension `json:"extensions"`
	}](t, daemontest.Call(t, handler(d), http.MethodGet, "/v1/extensions", ""))
	require.Equal(t, "enabled", listed.Extensions[0].Desired)

	daemontest.Call(t, handler(d), http.MethodDelete, "/v1/extensions/ext", "")
	require.Empty(t, d.Store.State.Extensions)
}

func TestExtensionRoutes_RemoveDetachesTheirFolders(t *testing.T) {
	d := daemontest.New(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s", Folders: []model.Folder{model.ExtensionFolder("ext", "s"), {ID: "other"}}}}

	daemontest.Call(t, handler(d), http.MethodDelete, "/v1/extensions/ext", "")

	require.True(t, d.Store.State.Spaces[0].Folders[0].Detached)
	require.False(t, d.Store.State.Spaces[0].Folders[1].Detached)
}

func handler(
	d *serving.Daemon,
) http.Handler {
	mux := http.NewServeMux()
	extroute.Register(mux, d)
	return mux
}
