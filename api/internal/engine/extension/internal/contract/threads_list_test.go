package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsListCase struct {
	name   string
	folder string
	held   []threadview.ThreadInfo
	want   []wittypes.ThreadInfo
	err    wittypes.Error
}

func TestThreadsList(t *testing.T) {
	turn := &threadview.TurnInfo{ID: "turn-1", Status: threadview.TurnDone, Text: "done"}
	tests := []testThreadsListCase{
		{
			name:   "the threads of an owned folder, wired",
			folder: rigFolderKey,
			held: []threadview.ThreadInfo{
				{ID: rigThread, FolderID: "id-" + rigFolderKey, Title: "one", Provider: "claude", State: threadview.ThreadRunning, LastTurn: turn, PendingMove: "wt:/b", MoveFailed: "busy"},
				{ID: rigOther, State: threadview.ThreadFailed},
				{ID: rigMinted, State: threadview.ThreadReady},
				{ID: "thread-p", State: threadview.ThreadPending},
			},
			want: []wittypes.ThreadInfo{
				{
					Id: "thread-9", FolderId: ptr("id-" + rigFolderKey), Title: "one", Provider: "claude", State: wittypes.ThreadStateRunning,
					LastTurn:    &wittypes.TurnInfo{Id: "turn-1", Status: wittypes.TurnStatusDone, Text: ptr("done")},
					PendingMove: ptr("wt:/b"), MoveFailed: ptr("busy"),
				},
				{Id: "thread-8", State: wittypes.ThreadStateFailed},
				{Id: "thread-new", State: wittypes.ThreadStateReady},
				{Id: "thread-p", State: wittypes.ThreadStatePending},
			},
		},
		{name: "an owned folder with none", folder: rigFolderKey, want: []wittypes.ThreadInfo{}},
		{
			name:   "a folder it does not own is invalid",
			folder: "wt:/other",
			err:    wittypes.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsListCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.held[rigFolderKey] = tt.held

	result, err := rig.api().List(rig.ctx(origin.User(), ""), tt.folder)

	require.NoError(t, err)
	if tt.err != nil {
		require.Equal(t, tt.err, failedWith(t, result))
		return
	}
	require.Equal(t, tt.want, result.Ok)
}

func TestThreadsListInsideMigrateHasNoSpace(t *testing.T) {
	rig := newThreadsRig()
	ctx := contract.Bind(context.Background(), model.Context{Origin: migrateOriginOf(t), IdempotencyKey: callKey})

	result, err := rig.api().List(ctx, rigFolderKey)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorInvalid{Value: "a Space is required"}, failedWith(t, result))
}
