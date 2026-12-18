package threadroute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/daemontest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/threadroute"
)

func spaceDaemon(
	t *testing.T,
	names ...string,
) *serving.Daemon {
	t.Helper()
	d := daemontest.New(t, names...)
	d.Store.State.Spaces = []*model.Space{{ID: "s"}}
	return d
}

func TestThreadRoutes_CreateAddsAThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, flags.Live)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","folder":"f"}`)

	require.Equal(t, []model.Thread{{Thread: "t", Folder: "f"}}, d.Store.State.Spaces[0].Threads)
	listed := daemontest.Data[[]model.Record](t, daemontest.Call(t, handler(d), http.MethodGet, "/v1/spaces/s/threads", ""))
	require.Equal(t, []model.Record{{ID: "t", Phase: "live"}}, listed)
}

func TestThreadRoutes_CreateWithFootersBranchesIntoAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	held := d.Store.State.Spaces[0]
	require.Len(t, held.Folders, 1)
	require.Equal(t, held.Folders[0].ID, held.Threads[0].Folder)
}

func TestThreadRoutes_BranchWithoutAThreadLeavesTheWorktree(t *testing.T) {
	d := spaceDaemon(t, flags.NoThread)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	require.Len(t, d.Store.State.Spaces[0].Folders, 1)
	require.Empty(t, d.Store.State.Spaces[0].Threads)
}

func TestThreadRoutes_PromptAddsAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	daemontest.Call(t, handler(d), http.MethodPost, "/v1/spaces/s/threads/t/prompts", "")

	require.Len(t, d.Store.State.Spaces[0].Folders, 1)
}

func TestThreadRoutes_DeleteRemovesThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, flags.Torn)
	held := d.Store.State.Spaces[0]
	held.Threads = []model.Thread{{Thread: "t"}}
	held.Records = []model.Record{{ID: "t"}}

	recorder := daemontest.Call(t, handler(d), http.MethodDelete, "/v1/spaces/s/threads/t", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Empty(t, held.Threads)
	require.Empty(t, held.Records)
}

func TestThreadRoutes_MoveRepointsTheThread(t *testing.T) {
	for _, names := range [][]string{nil, {flags.Torn}} {
		d := spaceDaemon(t, names...)
		d.Store.State.Spaces[0].Threads = []model.Thread{{Thread: "t", Folder: "a"}}

		daemontest.Call(t, handler(d), http.MethodPatch, "/v1/spaces/s/threads/t/placement", `{"parentId":"b"}`)

		require.Equal(t, []model.Thread{{Thread: "t", Folder: "b"}}, d.Store.State.Spaces[0].Threads)
	}
}

func handler(
	d *serving.Daemon,
) http.Handler {
	mux := http.NewServeMux()
	threadroute.Register(mux, d)
	return mux
}
