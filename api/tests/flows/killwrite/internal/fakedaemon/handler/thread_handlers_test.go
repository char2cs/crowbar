package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func spaceDaemon(
	t *testing.T,
	names ...string,
) *serving.Daemon {
	t.Helper()
	d := testkit.NewDaemon(t, names...)
	d.Store.State.Spaces = []*model.Space{{ID: "s"}}
	return d
}

func TestThreadRoutes_CreateAddsAThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, serving.Live)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","folder":"f"}`)

	require.Equal(t, []model.Thread{{Thread: "t", Folder: "f"}}, d.Store.State.Spaces[0].Threads)
	listed := testkit.Data[[]model.Record](t, testkit.Call(t, routes(d), http.MethodGet, "/v1/spaces/s/threads", ""))
	require.Equal(t, []model.Record{{ID: "t", Phase: "live"}}, listed)
}

func TestThreadRoutes_CreateRefusesAnUnknownLevel(t *testing.T) {
	d := spaceDaemon(t)

	recorder := testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","permissionLevel":"none-such"}`)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
	require.Equal(t, []string{"t"}, d.Store.State.Spaces[0].Refused)
	require.Empty(t, d.Store.State.Spaces[0].Threads)
}

func TestThreadRoutes_CreateWithFootersBranchesIntoAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	held := d.Store.State.Spaces[0]
	require.Len(t, held.Folders, 1)
	require.Equal(t, held.Folders[0].ID, held.Threads[0].Folder)
}

func TestThreadRoutes_BranchWithoutAThreadLeavesTheWorktree(t *testing.T) {
	d := spaceDaemon(t, serving.NoThread)

	testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	require.Len(t, d.Store.State.Spaces[0].Folders, 1)
	require.Empty(t, d.Store.State.Spaces[0].Threads)
}

func TestThreadRoutes_PromptAddsAWorktree(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	d := spaceDaemon(t)

	d.Store.State.Spaces[0].Threads = append(d.Store.State.Spaces[0].Threads, model.Thread{Thread: "t", Folder: "repo"})

	testkit.Call(t, routes(d), http.MethodPost, "/v1/spaces/s/threads/t/prompts", "")

	require.Len(t, d.Store.State.Spaces[0].Folders, 1)
	require.Equal(t, d.Store.State.Spaces[0].Folders[0].ID, d.Store.State.Spaces[0].Threads[0].Folder)
}

func TestThreadRoutes_DeleteRemovesThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, serving.Torn)
	held := d.Store.State.Spaces[0]
	held.Threads = []model.Thread{{Thread: "t"}}
	held.Records = []model.Record{{ID: "t"}}

	recorder := testkit.Call(t, routes(d), http.MethodDelete, "/v1/spaces/s/threads/t", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Empty(t, held.Threads)
	require.Empty(t, held.Records)
}

func TestThreadRoutes_MoveRepointsTheThread(t *testing.T) {
	for _, names := range [][]string{nil, {serving.Torn}} {
		d := spaceDaemon(t, names...)
		d.Store.State.Spaces[0].Threads = []model.Thread{{Thread: "t", Folder: "a"}}

		testkit.Call(t, routes(d), http.MethodPatch, "/v1/spaces/s/threads/t/placement", `{"parentId":"b"}`)

		require.Equal(t, []model.Thread{{Thread: "t", Folder: "b"}}, d.Store.State.Spaces[0].Threads)
	}
}
