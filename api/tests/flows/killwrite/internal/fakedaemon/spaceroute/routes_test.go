package spaceroute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/daemontest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/spaceroute"
)

func TestSpaceRoutes_CreateGivesEachExtensionAFolder(t *testing.T) {
	d := daemontest.New(t)
	d.Store.State.Extensions = []model.Extension{{ID: "git"}}

	created := daemontest.Data[map[string]string](t, daemontest.Call(t, handler(d), http.MethodPost, "/v1/spaces", ""))

	listed := daemontest.Data[[]map[string]string](t, daemontest.Call(t, handler(d), http.MethodGet, "/v1/spaces", ""))
	require.Equal(t, []map[string]string{{"id": created["id"]}}, listed)
	require.Equal(t, []model.Folder{model.ExtensionFolder("git", created["id"])}, d.Store.State.Spaces[0].Folders)
}

func TestSpaceRoutes_TreeListsFoldersAndThreads(t *testing.T) {
	d := daemontest.New(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s", Folders: []model.Folder{{ID: "f"}}, Threads: []model.Thread{{Thread: "t", Folder: "f"}}}}

	tree := daemontest.Data[struct {
		Folders []model.Folder `json:"folders"`
		Threads []model.Thread `json:"threads"`
	}](t, daemontest.Call(t, handler(d), http.MethodGet, "/v1/spaces/s/tree", ""))

	require.Len(t, tree.Folders, 1)
	require.Len(t, tree.Threads, 1)
}

func TestSpaceRoutes_TreeFailsWhenBroken(t *testing.T) {
	d := daemontest.New(t, flags.BadTree)

	require.Equal(t, http.StatusInternalServerError, daemontest.Call(t, handler(d), http.MethodGet, "/v1/spaces/s/tree", "").Code)
}

func TestSpaceRoutes_FolderCreateAppendsAFolder(t *testing.T) {
	d := daemontest.New(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s"}}

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/spaces/s/folders", `{"id":"f"}`)

	require.Equal(t, []model.Folder{{ID: "f"}}, d.Store.State.Spaces[0].Folders)
}

func TestSpaceRoutes_DeleteRemovesTheSpace(t *testing.T) {
	d := daemontest.New(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s"}, {ID: "other"}}

	recorder := daemontest.Call(t, handler(d), http.MethodDelete, "/v1/spaces/s", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "other", d.Store.State.Spaces[0].ID)
	require.Len(t, d.Store.State.Spaces, 1)
}

func TestSpaceRoutes_DeleteOfAnUnknownSpaceIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, daemontest.Call(t, handler(daemontest.New(t)), http.MethodDelete, "/v1/spaces/s", "").Code)
}

func handler(
	d *serving.Daemon,
) http.Handler {
	mux := http.NewServeMux()
	spaceroute.Register(mux, d)
	return mux
}
