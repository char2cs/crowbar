package daemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

func TestSpaceRoutes_CreateGivesEachExtensionAFolder(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Extensions = []world.FakeExtension{{ID: "git"}}

	created := data[map[string]string](t, call(t, d, http.MethodPost, "/v1/spaces", ""))

	listed := data[[]map[string]string](t, call(t, d, http.MethodGet, "/v1/spaces", ""))
	require.Equal(t, []map[string]string{{"id": created["id"]}}, listed)
	require.Equal(t, []world.FakeFolder{world.ExtensionFolder("git", created["id"])}, d.Store.state.Spaces[0].Folders)
}

func TestSpaceRoutes_TreeListsFoldersAndThreads(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "s", Folders: []world.FakeFolder{{ID: "f"}}, Threads: []world.FakeThread{{Thread: "t", Folder: "f"}}}}

	tree := data[struct {
		Folders []world.FakeFolder `json:"folders"`
		Threads []world.FakeThread `json:"threads"`
	}](t, call(t, d, http.MethodGet, "/v1/spaces/s/tree", ""))

	require.Len(t, tree.Folders, 1)
	require.Len(t, tree.Threads, 1)
}

func TestSpaceRoutes_TreeFailsWhenBroken(t *testing.T) {
	d := newDaemon(t, behaviour.FlagBadTree)

	require.Equal(t, http.StatusInternalServerError, call(t, d, http.MethodGet, "/v1/spaces/s/tree", "").Code)
}

func TestSpaceRoutes_FolderCreateAppendsAFolder(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "s"}}

	call(t, d, http.MethodPost, "/v1/spaces/s/folders", `{"id":"f"}`)

	require.Equal(t, []world.FakeFolder{{ID: "f"}}, d.Store.state.Spaces[0].Folders)
}

func TestSpaceRoutes_DeleteRemovesTheSpace(t *testing.T) {
	d := newDaemon(t)
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "s"}, {ID: "other"}}

	recorder := call(t, d, http.MethodDelete, "/v1/spaces/s", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "other", d.Store.state.Spaces[0].ID)
	require.Len(t, d.Store.state.Spaces, 1)
}

func TestSpaceRoutes_DeleteOfAnUnknownSpaceIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, call(t, newDaemon(t), http.MethodDelete, "/v1/spaces/s", "").Code)
}
