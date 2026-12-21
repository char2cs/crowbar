package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestSpaceRoutes_CreateGivesEachExtensionAFolder(t *testing.T) {
	d := testkit.NewDaemon(t)
	d.Store.State.Extensions = []model.Extension{{ID: "git"}}

	created := testkit.Data[map[string]string](t, testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces", ""))

	listed := testkit.Data[[]map[string]string](t, testkit.Call(t, routes(d), http.MethodGet, "/v1/spaces", ""))
	require.Equal(t, []map[string]string{{"id": created["id"]}}, listed)
	require.Equal(t, []model.Folder{model.ExtensionFolder("git", created["id"])}, d.Store.State.Spaces[0].Folders)
}

func TestSpaceRoutes_TreeListsFoldersAndThreads(t *testing.T) {
	d := testkit.NewDaemon(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s", Folders: []model.Folder{{ID: "f"}}, Threads: []model.Thread{{Thread: "t", Folder: "f"}}}}

	tree := testkit.Data[struct {
		Folders []model.Folder `json:"folders"`
		Threads []model.Thread `json:"threads"`
	}](t, testkit.Call(t, routes(d), http.MethodGet, "/v1/spaces/s/tree", ""))

	require.Len(t, tree.Folders, 1)
	require.Len(t, tree.Threads, 1)
}

func TestSpaceRoutes_TreeFailsWhenBroken(t *testing.T) {
	d := testkit.NewDaemon(t, serving.BadTree)

	require.Equal(t, http.StatusInternalServerError, testkit.Call(t, routes(d), http.MethodGet, "/v1/spaces/s/tree", "").Code)
}

func TestSpaceRoutes_FolderCreateAppendsAFolder(t *testing.T) {
	d := testkit.NewDaemon(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s"}}

	testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces/s/folders", `{"id":"f"}`)

	require.Equal(t, []model.Folder{{ID: "f"}}, d.Store.State.Spaces[0].Folders)
}

func TestSpaceRoutes_DeleteRemovesTheSpace(t *testing.T) {
	d := testkit.NewDaemon(t)
	d.Store.State.Spaces = []*model.Space{{ID: "s"}, {ID: "other"}}

	recorder := testkit.Call(t, routes(d), http.MethodDelete, "/v1/spaces/s", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "other", d.Store.State.Spaces[0].ID)
	require.Len(t, d.Store.State.Spaces, 1)
}

func TestSpaceRoutes_DeleteOfAnUnknownSpaceIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, testkit.Call(t, routes(testkit.NewDaemon(t)), http.MethodDelete, "/v1/spaces/s", "").Code)
}
