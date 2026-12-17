package fakedaemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpaceRoutes_CreateGivesEachExtensionAFolder(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Extensions = []fakeExtension{{ID: "git"}}

	created := data[map[string]string](t, call(t, d, http.MethodPost, "/v1/spaces", ""))

	listed := data[[]map[string]string](t, call(t, d, http.MethodGet, "/v1/spaces", ""))
	require.Equal(t, []map[string]string{{"id": created["id"]}}, listed)
	require.Equal(t, []fakeFolder{extensionFolder("git", created["id"])}, d.store.state.Spaces[0].Folders)
}

func TestSpaceRoutes_TreeListsFoldersAndThreads(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Spaces = []*fakeSpace{{ID: "s", Folders: []fakeFolder{{ID: "f"}}, Threads: []fakeThread{{Thread: "t", Folder: "f"}}}}

	tree := data[struct {
		Folders []fakeFolder `json:"folders"`
		Threads []fakeThread `json:"threads"`
	}](t, call(t, d, http.MethodGet, "/v1/spaces/s/tree", ""))

	require.Len(t, tree.Folders, 1)
	require.Len(t, tree.Threads, 1)
}

func TestSpaceRoutes_TreeFailsWhenBroken(t *testing.T) {
	d := newDaemon(t, FlagBadTree)

	require.Equal(t, http.StatusInternalServerError, call(t, d, http.MethodGet, "/v1/spaces/s/tree", "").Code)
}

func TestSpaceRoutes_FolderCreateAppendsAFolder(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Spaces = []*fakeSpace{{ID: "s"}}

	call(t, d, http.MethodPost, "/v1/spaces/s/folders", `{"id":"f"}`)

	require.Equal(t, []fakeFolder{{ID: "f"}}, d.store.state.Spaces[0].Folders)
}

func TestSpaceRoutes_DeleteRemovesTheSpace(t *testing.T) {
	d := newDaemon(t)
	d.store.state.Spaces = []*fakeSpace{{ID: "s"}, {ID: "other"}}

	recorder := call(t, d, http.MethodDelete, "/v1/spaces/s", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "other", d.store.state.Spaces[0].ID)
	require.Len(t, d.store.state.Spaces, 1)
}

func TestSpaceRoutes_DeleteOfAnUnknownSpaceIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, call(t, newDaemon(t), http.MethodDelete, "/v1/spaces/s", "").Code)
}
