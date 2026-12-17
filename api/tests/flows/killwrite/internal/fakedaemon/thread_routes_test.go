package fakedaemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func spaceDaemon(
	t *testing.T,
	flags ...string,
) *fakeDaemon {
	t.Helper()
	d := newDaemon(t, flags...)
	d.store.state.Spaces = []*fakeSpace{{ID: "s"}}
	return d
}

func TestThreadRoutes_CreateAddsAThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, FlagLive)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","folder":"f"}`)

	require.Equal(t, []fakeThread{{Thread: "t", Folder: "f"}}, d.store.state.Spaces[0].Threads)
	listed := data[[]fakeRecord](t, call(t, d, http.MethodGet, "/v1/spaces/s/threads", ""))
	require.Equal(t, []fakeRecord{{ID: "t", Phase: phaseLive}}, listed)
}

func TestThreadRoutes_CreateWithFootersBranchesIntoAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	held := d.store.state.Spaces[0]
	require.Len(t, held.Folders, 1)
	require.Equal(t, held.Folders[0].ID, held.Threads[0].Folder)
}

func TestThreadRoutes_BranchWithoutAThreadLeavesTheWorktree(t *testing.T) {
	d := spaceDaemon(t, FlagNoThread)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	require.Len(t, d.store.state.Spaces[0].Folders, 1)
	require.Empty(t, d.store.state.Spaces[0].Threads)
}

func TestThreadRoutes_PromptAddsAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads/t/prompts", "")

	require.Len(t, d.store.state.Spaces[0].Folders, 1)
}

func TestThreadRoutes_DeleteRemovesThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, FlagTorn)
	held := d.store.state.Spaces[0]
	held.Threads = []fakeThread{{Thread: "t"}}
	held.Records = []fakeRecord{{ID: "t"}}

	recorder := call(t, d, http.MethodDelete, "/v1/spaces/s/threads/t", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Empty(t, held.Threads)
	require.Empty(t, held.Records)
}

func TestThreadRoutes_MoveRepointsTheThread(t *testing.T) {
	for _, flags := range [][]string{nil, {FlagTorn}} {
		d := spaceDaemon(t, flags...)
		d.store.state.Spaces[0].Threads = []fakeThread{{Thread: "t", Folder: "a"}}

		call(t, d, http.MethodPatch, "/v1/spaces/s/threads/t/placement", `{"parentId":"b"}`)

		require.Equal(t, []fakeThread{{Thread: "t", Folder: "b"}}, d.store.state.Spaces[0].Threads)
	}
}
