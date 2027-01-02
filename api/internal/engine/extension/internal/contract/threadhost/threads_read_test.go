package threadhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsGetScopeCase struct {
	name    string
	origin  func(*testing.T) event.Origin
	thread  thread.ID
	arrange func(*threadsRig)
	want    wittypes.Error
}

func TestThreadsGetScope(t *testing.T) {
	missing := wittypes.ErrorNotFound{Value: "thread " + string(rigThread)}
	tests := []testThreadsGetScopeCase{
		{
			name:    "a thread it created",
			origin:  eventOrigin,
			arrange: func(r *threadsRig) { r.know(rigThread); r.created[rigThread] = true },
		},
		{
			name:    "the call's own thread",
			origin:  userOrigin,
			thread:  rigThread,
			arrange: func(r *threadsRig) { r.know(rigThread) },
		},
		{
			name:    "the call's own thread from a page is out of scope",
			origin:  pageOrigin,
			thread:  rigThread,
			arrange: func(r *threadsRig) { r.know(rigThread) },
			want:    missing,
		},
		{
			name:    "a thread sitting in one of its folders",
			origin:  eventOrigin,
			arrange: func(r *threadsRig) { r.hold(rigFolderKey, threadview.ThreadInfo{ID: rigThread}) },
		},
		{
			name:    "a thread it asked to move",
			origin:  eventOrigin,
			arrange: func(r *threadsRig) { r.infos[rigThread] = threadview.ThreadInfo{ID: rigThread, MovedBy: gitOwner} },
		},
		{
			name:    "a thread another extension asked to move",
			origin:  eventOrigin,
			arrange: func(r *threadsRig) { r.infos[rigThread] = threadview.ThreadInfo{ID: rigThread, MovedBy: "other"} },
			want:    missing,
		},
		{
			name:    "a thread elsewhere",
			origin:  userOrigin,
			arrange: func(r *threadsRig) { r.know(rigThread) },
			want:    missing,
		},
		{name: "a thread that does not exist", origin: userOrigin, arrange: func(*threadsRig) {}, want: wittypes.ErrorNotFound{Value: "thread " + string(rigThread)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsGetScopeCase) run(t *testing.T) {
	rig := newThreadsRig()
	tt.arrange(rig)

	result, err := rig.api().Get(rig.ctx(tt.origin(t), tt.thread), string(rigThread))

	require.NoError(t, err)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.Equal(t, string(rigThread), result.Ok.Id)
}

func TestThreadsGetNeedsNoGrant(t *testing.T) {
	rig := newThreadsRig()
	rig.grants = map[string]error{}
	rig.know(rigThread)
	rig.created[rigThread] = true

	result, err := rig.api().Get(rig.ctx(event.UserOrigin(), ""), string(rigThread))

	require.NoError(t, err)
	require.False(t, result.Failed)
}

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

	result, err := rig.api().List(rig.ctx(event.UserOrigin(), ""), tt.folder)

	require.NoError(t, err)
	if tt.err != nil {
		require.Equal(t, tt.err, failedWith(t, result))
		return
	}
	require.Equal(t, tt.want, result.Ok)
}

func TestThreadsListInsideMigrateHasNoSpace(t *testing.T) {
	rig := newThreadsRig()
	ctx := bound.Bind(context.Background(), model.Context{Origin: migrateOriginOf(t), IdempotencyKey: callKey})

	result, err := rig.api().List(ctx, rigFolderKey)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorInvalid{Value: "a Space is required"}, failedWith(t, result))
}
