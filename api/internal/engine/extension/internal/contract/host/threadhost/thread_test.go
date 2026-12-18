package threadhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func migrateOriginOf(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return scopetest.MustOrigin(t, domain.OriginKindEvent, "migrate")
}

func pageOrigin(
	t *testing.T,
) domain.Origin {
	t.Helper()
	return scopetest.MustOrigin(t, domain.OriginKindPage, "panel")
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
	rig := threadtest.NewThreadsRig()

	result, err := rig.Api().Get(context.Background(), string(threadtest.RigThread))

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorFailed{Value: "the call has no context"}, threadtest.FailedWith(t, result))
}

func TestThreadsAreAnImportsMember(t *testing.T) {
	rig := threadtest.NewThreadsRig()

	imports := runtime.Host{Threads: rig.Api()}

	require.NotNil(t, imports.Threads)
}

func TestThreadsGateOnAgentsStart(t *testing.T) {
	tests := []testThreadsNeedACallContextCase{
		{name: "not in the manifest", grants: map[string]error{}, want: wantRefused("not in manifest")},
		{
			name:   "needs approval",
			grants: map[string]error{"agents:start": gatetest.NeedsApproval("agents:start")},
			want:   runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: "agents:start"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsNeedACallContextCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Grants = tt.grants
	api := rig.Api()
	ctx := rig.Ctx(domain.UserOrigin(), "")

	created, _ := api.Create(ctx, runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey})
	posted, _ := api.Post(ctx, string(threadtest.RigThread), "hi")
	moved, _ := api.Move(ctx, string(threadtest.RigThread), threadtest.RigFolderKey, nil, nil)
	deleted, _ := api.Delete(ctx, string(threadtest.RigThread))

	require.Equal(t, tt.want, threadtest.FailedWith(t, created))
	require.Equal(t, tt.want, threadtest.FailedWith(t, posted))
	require.Equal(t, tt.want, threadtest.FailedWith(t, moved))
	require.Equal(t, tt.want, threadtest.FailedWith(t, deleted))
	require.Empty(t, rig.Made)
}

type testThreadsGetScopeCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	thread  domain.ThreadID
	arrange func(*threadtest.ThreadsRig)
	want    runtime.Error
}

func TestThreadsGetScope(t *testing.T) {
	missing := runtime.ErrorNotFound{Value: "thread " + string(threadtest.RigThread)}
	tests := []testThreadsGetScopeCase{
		{
			name:    "a thread it created",
			origin:  foldertest.EventOrigin,
			arrange: func(r *threadtest.ThreadsRig) { r.Know(threadtest.RigThread); r.Created[threadtest.RigThread] = true },
		},
		{
			name:    "the call's own thread",
			origin:  foldertest.UserOrigin,
			thread:  threadtest.RigThread,
			arrange: func(r *threadtest.ThreadsRig) { r.Know(threadtest.RigThread) },
		},
		{
			name:    "the call's own thread from a page is out of scope",
			origin:  pageOrigin,
			thread:  threadtest.RigThread,
			arrange: func(r *threadtest.ThreadsRig) { r.Know(threadtest.RigThread) },
			want:    missing,
		},
		{
			name:   "a thread sitting in one of its folders",
			origin: foldertest.EventOrigin,
			arrange: func(r *threadtest.ThreadsRig) {
				r.Hold(threadtest.RigFolderKey, threadview.ThreadInfo{ID: threadtest.RigThread})
			},
		},
		{
			name:    "a thread elsewhere",
			origin:  foldertest.UserOrigin,
			arrange: func(r *threadtest.ThreadsRig) { r.Know(threadtest.RigThread) },
			want:    missing,
		},
		{name: "a thread that does not exist", origin: foldertest.UserOrigin, arrange: func(*threadtest.ThreadsRig) {}, want: runtime.ErrorNotFound{Value: "thread " + string(threadtest.RigThread)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsGetScopeCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	tt.arrange(rig)

	result, err := rig.Api().Get(rig.Ctx(tt.origin(t), tt.thread), string(threadtest.RigThread))

	require.NoError(t, err)
	if tt.want != nil {
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
		return
	}
	require.Equal(t, string(threadtest.RigThread), result.Ok.Id)
}

func TestThreadsGetNeedsNoGrant(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Grants = map[string]error{}
	rig.Know(threadtest.RigThread)
	rig.Created[threadtest.RigThread] = true

	result, err := rig.Api().Get(rig.Ctx(domain.UserOrigin(), ""), string(threadtest.RigThread))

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
			folder: threadtest.RigFolderKey,
			held: []threadview.ThreadInfo{
				{ID: threadtest.RigThread, FolderID: "id-" + threadtest.RigFolderKey, Title: "one", Provider: "claude", State: threadview.ThreadRunning, LastTurn: turn, PendingMove: "wt:/b", MoveFailed: "busy"},
				{ID: threadtest.RigOther, State: threadview.ThreadFailed},
				{ID: threadtest.RigMinted, State: threadview.ThreadReady},
				{ID: "thread-p", State: threadview.ThreadPending},
			},
			want: []runtime.ThreadInfo{
				{
					Id: "thread-9", FolderId: foldertest.Ptr("id-" + threadtest.RigFolderKey), Title: "one", Provider: "claude", State: runtime.ThreadStateRunning,
					LastTurn:    &runtime.TurnInfo{Id: "turn-1", Status: runtime.TurnStatusDone, Text: foldertest.Ptr("done")},
					PendingMove: foldertest.Ptr("wt:/b"), MoveFailed: foldertest.Ptr("busy"),
				},
				{Id: "thread-8", State: runtime.ThreadStateFailed},
				{Id: "thread-new", State: runtime.ThreadStateReady},
				{Id: "thread-p", State: runtime.ThreadStatePending},
			},
		},
		{name: "an owned folder with none", folder: threadtest.RigFolderKey, want: []runtime.ThreadInfo{}},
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
	rig := threadtest.NewThreadsRig()
	rig.Held[threadtest.RigFolderKey] = tt.held

	result, err := rig.Api().List(rig.Ctx(domain.UserOrigin(), ""), tt.folder)

	require.NoError(t, err)
	if tt.err != nil {
		require.Equal(t, tt.err, threadtest.FailedWith(t, result))
		return
	}
	require.Equal(t, tt.want, result.Ok)
}

func TestThreadsListInsideMigrateHasNoSpace(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	ctx := bound.Bind(context.Background(), model.Context{Origin: migrateOriginOf(t), IdempotencyKey: foldertest.CallKey})

	result, err := rig.Api().List(ctx, threadtest.RigFolderKey)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorInvalid{Value: "a Space is required"}, threadtest.FailedWith(t, result))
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
		{name: "a listed thread from a user action", origin: foldertest.UserOrigin, listed: true, deleted: []domain.ThreadID{threadtest.RigThread}},
		{
			name:   "an agent chain",
			origin: foldertest.AgentOrigin, listed: true,
			want: wantRefused("threads.delete needs a call chain rooted in a user action"),
		},
		{
			name:   "an event chain",
			origin: foldertest.EventOrigin, listed: true,
			want: wantRefused("threads.delete needs a call chain rooted in a user action"),
		},
		{name: "a thread list does not return", origin: foldertest.UserOrigin, want: wantRefused("the thread is outside what this extension may reach")},
		{
			name:   "a working thread, refused by the Threads port",
			origin: foldertest.UserOrigin, listed: true, failure: working,
			want:    wantRefused(working.Error()),
			deleted: []domain.ThreadID{threadtest.RigThread},
		},
		{
			name:   "any other port failure",
			origin: foldertest.UserOrigin, listed: true, failure: foldertest.AssertErr("db down"),
			want:    runtime.ErrorFailed{Value: "contract: threads delete: db down"},
			deleted: []domain.ThreadID{threadtest.RigThread},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsDeleteCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Know(threadtest.RigThread)
	if tt.listed {
		rig.Hold(threadtest.RigFolderKey, threadview.ThreadInfo{ID: threadtest.RigThread})
	}
	rig.Failure = tt.failure

	result, err := rig.Api().Delete(rig.Ctx(tt.origin(t), ""), string(threadtest.RigThread))

	require.NoError(t, err)
	require.Equal(t, tt.deleted, rig.Deletes)
	if tt.want != nil {
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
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
		{name: "a thread it created, from a user", origin: foldertest.UserOrigin, created: true, posted: []string{"hello"}},
		{name: "a thread it created, from an agent", origin: foldertest.AgentOrigin, created: true, posted: []string{"hello"}},
		{name: "a thread it did not create", origin: foldertest.UserOrigin, want: wantRefused("only threads this extension created")},
		{
			name:    "an event chain",
			origin:  foldertest.EventOrigin,
			created: true,
			want:    wantRefused("agents:start needs a call chain rooted in a user or agent action"),
		},
		{
			name:    "a port failure",
			origin:  foldertest.UserOrigin,
			created: true,
			failure: foldertest.AssertErr("no runner"),
			want:    runtime.ErrorFailed{Value: "contract: threads post: no runner"},
			posted:  []string{"hello"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsPostCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Created[threadtest.RigThread] = tt.created
	rig.Failure = tt.failure

	result, err := rig.Api().Post(rig.Ctx(tt.origin(t), ""), string(threadtest.RigThread), "hello")

	require.NoError(t, err)
	require.Equal(t, tt.posted, rig.Posts)
	if tt.want != nil {
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}
