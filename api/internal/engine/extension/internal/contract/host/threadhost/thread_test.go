package threadhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func migrateOriginOf(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return MustOrigin(t, domain.OriginKindEvent, "migrate")
}

func pageOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return MustOrigin(t, domain.OriginKindPage, "panel")
}

func wantRefused(
	reason string,
) runtime.Error {
	return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: reason}}
}

type testThreadsNeedACallContextCase struct {
	name   string
	grants map[string]error
	want   runtime.Error
}

func TestThreadsNeedACallContext(t *testing.T) {
	rig := NewThreadsRig()

	result, err := rig.Api().Get(context.Background(), string(RigThread))

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorFailed{Value: "the call has no context"}, FailedWith(t, result))
}

func TestThreadsAreAnImportsMember(t *testing.T) {
	rig := NewThreadsRig()

	imports := runtime.Host{Threads: rig.Api()}

	require.NotNil(t, imports.Threads)
}

func TestThreadsGateOnAgentsStart(t *testing.T) {
	tests := []testThreadsNeedACallContextCase{
		{name: "not in the manifest", grants: map[string]error{}, want: wantRefused("not in manifest")},
		{
			name:   "needs approval",
			grants: map[string]error{"agents:start": NeedsApproval("agents:start")},
			want:   runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "agents:start"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsNeedACallContextCase) run(t *testing.T) {
	rig := NewThreadsRig()
	rig.Grants = tt.grants
	api := rig.Api()
	ctx := rig.Ctx(domain.UserOrigin(), "")

	created, _ := api.Create(ctx, runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey})
	posted, _ := api.Post(ctx, string(RigThread), "hi")
	moved, _ := api.Move(ctx, string(RigThread), RigFolderKey, nil, nil)
	deleted, _ := api.Delete(ctx, string(RigThread))

	require.Equal(t, tt.want, FailedWith(t, created))
	require.Equal(t, tt.want, FailedWith(t, posted))
	require.Equal(t, tt.want, FailedWith(t, moved))
	require.Equal(t, tt.want, FailedWith(t, deleted))
	require.Empty(t, rig.Made)
}

type testThreadsGetScopeCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	thread  domain.ThreadID
	arrange func(*threadsRig)
	want    runtime.Error
}

func TestThreadsGetScope(t *testing.T) {
	missing := runtime.ErrorNotFound{Value: "thread " + string(RigThread)}
	tests := []testThreadsGetScopeCase{
		{
			name:    "a thread it created",
			origin:  EventOrigin,
			arrange: func(r *threadsRig) { r.Know(RigThread); r.Created[RigThread] = true },
		},
		{
			name:    "the call's own thread",
			origin:  UserOrigin,
			thread:  RigThread,
			arrange: func(r *threadsRig) { r.Know(RigThread) },
		},
		{
			name:    "the call's own thread from a page is out of scope",
			origin:  pageOrigin,
			thread:  RigThread,
			arrange: func(r *threadsRig) { r.Know(RigThread) },
			want:    missing,
		},
		{
			name:   "a thread sitting in one of its folders",
			origin: EventOrigin,
			arrange: func(r *threadsRig) {
				r.Hold(RigFolderKey, threadview.ThreadInfo{ID: RigThread})
			},
		},
		{
			name:    "a thread elsewhere",
			origin:  UserOrigin,
			arrange: func(r *threadsRig) { r.Know(RigThread) },
			want:    missing,
		},
		{name: "a thread that does not exist", origin: UserOrigin, arrange: func(*threadsRig) {}, want: runtime.ErrorNotFound{Value: "thread " + string(RigThread)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsGetScopeCase) run(t *testing.T) {
	rig := NewThreadsRig()
	tt.arrange(rig)

	result, err := rig.Api().Get(rig.Ctx(tt.origin(t), tt.thread), string(RigThread))

	require.NoError(t, err)
	if tt.want != nil {
		require.Equal(t, tt.want, FailedWith(t, result))
		return
	}
	require.Equal(t, string(RigThread), result.Ok.Id)
}

func TestThreadsGetNeedsNoGrant(t *testing.T) {
	rig := NewThreadsRig()
	rig.Grants = map[string]error{}
	rig.Know(RigThread)
	rig.Created[RigThread] = true

	result, err := rig.Api().Get(rig.Ctx(domain.UserOrigin(), ""), string(RigThread))

	require.NoError(t, err)
	require.False(t, result.Failed)
}

type testThreadsListCase struct {
	name   string
	folder string
	held   []threadview.ThreadInfo
	want   []runtime.ThreadInfo
	err    runtime.Error
}

func TestThreadsList(t *testing.T) {
	turn := &threadview.TurnInfo{ID: "turn-1", Status: threadview.TurnDone, Text: "done"}
	tests := []testThreadsListCase{
		{
			name:   "the threads of an owned folder, wired",
			folder: RigFolderKey,
			held: []threadview.ThreadInfo{
				{ID: RigThread, FolderID: "id-" + RigFolderKey, Title: "one", Provider: "claude", State: threadview.ThreadRunning, LastTurn: turn, PendingMove: "wt:/b", MoveFailed: "busy"},
				{ID: RigOther, State: threadview.ThreadFailed},
				{ID: RigMinted, State: threadview.ThreadReady},
				{ID: "thread-p", State: threadview.ThreadPending},
			},
			want: []runtime.ThreadInfo{
				{
					Id: "thread-9", FolderId: Ptr("id-" + RigFolderKey), Title: "one", Provider: "claude", State: runtime.ThreadStateRunning,
					LastTurn:    &runtime.TurnInfo{Id: "turn-1", Status: runtime.TurnStatusDone, Text: Ptr("done")},
					PendingMove: Ptr("wt:/b"), MoveFailed: Ptr("busy"),
				},
				{Id: "thread-8", State: runtime.ThreadStateFailed},
				{Id: "thread-new", State: runtime.ThreadStateReady},
				{Id: "thread-p", State: runtime.ThreadStatePending},
			},
		},
		{name: "an owned folder with none", folder: RigFolderKey, want: []runtime.ThreadInfo{}},
		{
			name:   "a folder it does not own is invalid",
			folder: "wt:/other",
			err:    runtime.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsListCase) run(t *testing.T) {
	rig := NewThreadsRig()
	rig.Held[RigFolderKey] = tt.held

	result, err := rig.Api().List(rig.Ctx(domain.UserOrigin(), ""), tt.folder)

	require.NoError(t, err)
	if tt.err != nil {
		require.Equal(t, tt.err, FailedWith(t, result))
		return
	}
	require.Equal(t, tt.want, result.Ok)
}

func TestThreadsListInsideMigrateHasNoSpace(t *testing.T) {
	rig := NewThreadsRig()
	ctx := bound.Bind(context.Background(), model.Context{Origin: migrateOriginOf(t), IdempotencyKey: CallKey})

	result, err := rig.Api().List(ctx, RigFolderKey)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorInvalid{Value: "a Space is required"}, FailedWith(t, result))
}

type testThreadsDeleteCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	listed  bool
	failure error
	want    runtime.Error
	deleted []domain.ThreadID
}

func TestThreadsDelete(t *testing.T) {
	working := problem.New(problem.OperationRunning, "a thread is working")
	tests := []testThreadsDeleteCase{
		{name: "a listed thread from a user action", origin: UserOrigin, listed: true, deleted: []domain.ThreadID{RigThread}},
		{
			name:   "an agent chain",
			origin: AgentOrigin, listed: true,
			want: wantRefused("threads.delete needs a call chain rooted in a user action"),
		},
		{
			name:   "an event chain",
			origin: EventOrigin, listed: true,
			want: wantRefused("threads.delete needs a call chain rooted in a user action"),
		},
		{name: "a thread list does not return", origin: UserOrigin, want: wantRefused("the thread is outside what this extension may reach")},
		{
			name:   "a working thread, refused by the Threads port",
			origin: UserOrigin, listed: true, failure: working,
			want:    wantRefused(working.Error()),
			deleted: []domain.ThreadID{RigThread},
		},
		{
			name:   "any other port failure",
			origin: UserOrigin, listed: true, failure: AssertErr("db down"),
			want:    runtime.ErrorFailed{Value: "contract: threads delete: db down"},
			deleted: []domain.ThreadID{RigThread},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsDeleteCase) run(t *testing.T) {
	rig := NewThreadsRig()
	rig.Know(RigThread)
	if tt.listed {
		rig.Hold(RigFolderKey, threadview.ThreadInfo{ID: RigThread})
	}
	rig.Failure = tt.failure

	result, err := rig.Api().Delete(rig.Ctx(tt.origin(t), ""), string(RigThread))

	require.NoError(t, err)
	require.Equal(t, tt.deleted, rig.Deletes)
	if tt.want != nil {
		require.Equal(t, tt.want, FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}

type testThreadsPostCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	created bool
	failure error
	want    runtime.Error
	posted  []string
}

func TestThreadsPost(t *testing.T) {
	tests := []testThreadsPostCase{
		{name: "a thread it created, from a user", origin: UserOrigin, created: true, posted: []string{"hello"}},
		{name: "a thread it created, from an agent", origin: AgentOrigin, created: true, posted: []string{"hello"}},
		{name: "a thread it did not create", origin: UserOrigin, want: wantRefused("only threads this extension created")},
		{
			name:    "an event chain",
			origin:  EventOrigin,
			created: true,
			want:    wantRefused("agents:start needs a call chain rooted in a user or agent action"),
		},
		{
			name:    "a port failure",
			origin:  UserOrigin,
			created: true,
			failure: AssertErr("no runner"),
			want:    runtime.ErrorFailed{Value: "contract: threads post: no runner"},
			posted:  []string{"hello"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsPostCase) run(t *testing.T) {
	rig := NewThreadsRig()
	rig.Created[RigThread] = tt.created
	rig.Failure = tt.failure

	result, err := rig.Api().Post(rig.Ctx(tt.origin(t), ""), string(RigThread), "hello")

	require.NoError(t, err)
	require.Equal(t, tt.posted, rig.Posts)
	if tt.want != nil {
		require.Equal(t, tt.want, FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}
