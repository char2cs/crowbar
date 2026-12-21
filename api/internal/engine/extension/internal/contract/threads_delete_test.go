package contract_test

import (
	"testing"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
)

type testThreadsDeleteCase struct {
	name    string
	origin  func(*testing.T) origin.Origin
	listed  bool
	failure error
	want    wittypes.Error
	deleted []thread.ID
}

func TestThreadsDelete(t *testing.T) {
	working := problem.New(problem.OperationRunning, "a thread is working")
	tests := []testThreadsDeleteCase{
		{name: "a listed thread from a user action", origin: userOrigin, listed: true, deleted: []thread.ID{rigThread}},
		{
			name:   "an agent chain",
			origin: agentOrigin, listed: true,
			want: wantRefused("threads.delete needs a call chain rooted in a user action"),
		},
		{
			name:   "an event chain",
			origin: eventOrigin, listed: true,
			want: wantRefused("threads.delete needs a call chain rooted in a user action"),
		},
		{name: "a thread list does not return", origin: userOrigin, want: wantRefused("the thread is outside what this extension may reach")},
		{
			name:   "a working thread, refused by the Threads port",
			origin: userOrigin, listed: true, failure: working,
			want:    wantRefused(working.Error()),
			deleted: []thread.ID{rigThread},
		},
		{
			name:   "any other port failure",
			origin: userOrigin, listed: true, failure: assertErr("db down"),
			want:    wittypes.ErrorFailed{Value: "contract: threads delete: db down"},
			deleted: []thread.ID{rigThread},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsDeleteCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.know(rigThread)
	if tt.listed {
		rig.hold(rigFolderKey, threadview.ThreadInfo{ID: rigThread})
	}
	rig.failure = tt.failure

	result, err := rig.api().Delete(rig.ctx(tt.origin(t), ""), string(rigThread))

	require.NoError(t, err)
	require.Equal(t, tt.deleted, rig.deletes)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}
