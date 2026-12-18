package daemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

func spaceDaemon(
	t *testing.T,
	flags ...string,
) *FakeDaemon {
	t.Helper()
	d := newDaemon(t, flags...)
	d.Store.state.Spaces = []*world.FakeSpace{{ID: "s"}}
	return d
}

func TestThreadRoutes_CreateAddsAThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, behaviour.FlagLive)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","folder":"f"}`)

	require.Equal(t, []world.FakeThread{{Thread: "t", Folder: "f"}}, d.Store.state.Spaces[0].Threads)
	listed := data[[]world.FakeRecord](t, call(t, d, http.MethodGet, "/v1/spaces/s/threads", ""))
	require.Equal(t, []world.FakeRecord{{ID: "t", Phase: phaseLive}}, listed)
}

func TestThreadRoutes_CreateWithFootersBranchesIntoAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	held := d.Store.state.Spaces[0]
	require.Len(t, held.Folders, 1)
	require.Equal(t, held.Folders[0].ID, held.Threads[0].Folder)
}

func TestThreadRoutes_BranchWithoutAThreadLeavesTheWorktree(t *testing.T) {
	d := spaceDaemon(t, behaviour.FlagNoThread)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads", `{"id":"t","footers":[{}]}`)

	require.Len(t, d.Store.state.Spaces[0].Folders, 1)
	require.Empty(t, d.Store.state.Spaces[0].Threads)
}

func TestThreadRoutes_PromptAddsAWorktree(t *testing.T) {
	d := spaceDaemon(t)

	call(t, d, http.MethodPost, "/v1/spaces/s/threads/t/prompts", "")

	require.Len(t, d.Store.state.Spaces[0].Folders, 1)
}

func TestThreadRoutes_DeleteRemovesThreadAndRecord(t *testing.T) {
	d := spaceDaemon(t, behaviour.FlagTorn)
	held := d.Store.state.Spaces[0]
	held.Threads = []world.FakeThread{{Thread: "t"}}
	held.Records = []world.FakeRecord{{ID: "t"}}

	recorder := call(t, d, http.MethodDelete, "/v1/spaces/s/threads/t", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Empty(t, held.Threads)
	require.Empty(t, held.Records)
}

func TestThreadRoutes_MoveRepointsTheThread(t *testing.T) {
	for _, flags := range [][]string{nil, {behaviour.FlagTorn}} {
		d := spaceDaemon(t, flags...)
		d.Store.state.Spaces[0].Threads = []world.FakeThread{{Thread: "t", Folder: "a"}}

		call(t, d, http.MethodPatch, "/v1/spaces/s/threads/t/placement", `{"parentId":"b"}`)

		require.Equal(t, []world.FakeThread{{Thread: "t", Folder: "b"}}, d.Store.state.Spaces[0].Threads)
	}
}
