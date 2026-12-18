package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsDeleteCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	listed  bool
	failure error
	want    wittypes.Error
	deleted []domain.ThreadID
}

func TestThreadsDelete(t *testing.T) {
	working := problem.New(problem.OperationRunning, "a thread is working")
	tests := []testThreadsDeleteCase{
		{name: "a listed thread from a user action", origin: userOrigin, listed: true, deleted: []domain.ThreadID{rigThread}},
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
			deleted: []domain.ThreadID{rigThread},
		},
		{
			name:   "any other port failure",
			origin: userOrigin, listed: true, failure: assertErr("db down"),
			want:    wittypes.ErrorFailed{Value: "contract: threads delete: db down"},
			deleted: []domain.ThreadID{rigThread},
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
		rig.hold(rigFolderKey, model.ThreadInfo{ID: rigThread})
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
