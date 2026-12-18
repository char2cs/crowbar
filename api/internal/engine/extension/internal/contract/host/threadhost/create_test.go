package threadhost_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type testThreadsCreateCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	thread  domain.ThreadID
	spec    runtime.ThreadSpec
	depth   int
	failure error
	want    runtime.Error
	carried int
	made    []threadview.ThreadSpec
}

func TestThreadsCreate(t *testing.T) {
	prompt := "go"
	provider := "claude"
	loop := wantRefused("loop")
	startsOnly := wantRefused("agents:start needs a call chain rooted in a user or agent action")
	tests := []testThreadsCreateCase{
		{
			name:   "a user action makes a ready thread with no prompt",
			origin: foldertest.UserOrigin,
			spec:   runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey},
			made:   []threadview.ThreadSpec{{SpaceID: foldertest.SpaceID, Folder: threadtest.RigFolderKey}},
		},
		{
			name:   "a prompt and provider reach the Threads port",
			origin: foldertest.UserOrigin,
			spec:   runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey, Prompt: &prompt, Provider: &provider},
			made:   []threadview.ThreadSpec{{SpaceID: foldertest.SpaceID, Folder: threadtest.RigFolderKey, Prompt: prompt, Provider: provider}},
		},
		{
			name:    "an agent call carries its chain one hop on",
			origin:  foldertest.AgentOrigin,
			thread:  threadtest.RigThread,
			depth:   2,
			spec:    runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey},
			carried: 3,
			made:    []threadview.ThreadSpec{{SpaceID: foldertest.SpaceID, Folder: threadtest.RigFolderKey}},
		},
		{
			name:    "the fourth hop is the last",
			origin:  foldertest.AgentOrigin,
			thread:  threadtest.RigThread,
			depth:   3,
			spec:    runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey},
			carried: 4,
			made:    []threadview.ThreadSpec{{SpaceID: foldertest.SpaceID, Folder: threadtest.RigFolderKey}},
		},
		{
			name:   "a fifth hop is a loop",
			origin: foldertest.AgentOrigin,
			thread: threadtest.RigThread,
			depth:  4,
			spec:   runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey},
			want:   loop,
		},
		{name: "an event chain is refused", origin: foldertest.EventOrigin, spec: runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey}, want: startsOnly},
		{name: "a page chain is refused", origin: pageOrigin, spec: runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey}, want: startsOnly},
		{
			name:   "a folder it does not own is invalid",
			origin: foldertest.UserOrigin,
			spec:   runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: "wt:/other"},
			want:   runtime.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
		{
			name:   "no Space is invalid",
			origin: foldertest.UserOrigin,
			spec:   runtime.ThreadSpec{Folder: threadtest.RigFolderKey},
			want:   runtime.ErrorInvalid{Value: "a Space is required"},
		},
		{
			name:    "a port failure is the guest's failure",
			origin:  foldertest.UserOrigin,
			spec:    runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey},
			failure: foldertest.AssertErr("runner gone"),
			want:    runtime.ErrorFailed{Value: "contract: threads create: runner gone"},
			made:    []threadview.ThreadSpec{{SpaceID: foldertest.SpaceID, Folder: threadtest.RigFolderKey}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsCreateCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Depths[threadtest.RigThread] = tt.depth
	rig.Failure = tt.failure
	api := rig.Api()

	result, err := api.Create(rig.Ctx(tt.origin(t), tt.thread), tt.spec)

	require.NoError(t, err)
	require.Equal(t, tt.made, rig.Made)
	if tt.want != nil {
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
	require.Equal(t, string(threadtest.RigMinted), result.Ok)
	require.True(t, rig.Created[threadtest.RigMinted])
	require.Equal(t, tt.carried, rig.Carried[threadtest.RigMinted])
}

func TestThreadsCreateKeepsTwoCreatesOfOneCall(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	api := rig.Api()
	ctx := rig.Ctx(domain.UserOrigin(), "")
	spec := runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey}

	first, _ := api.Create(ctx, spec)
	second, _ := api.Create(ctx, spec)

	require.Len(t, rig.Made, 2)
	require.Equal(t, string(threadtest.RigMinted), first.Ok)
	require.Equal(t, string(threadtest.RigMinted), second.Ok)
}

func TestThreadsCreateReplaysARerunWithTheSameKey(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	ctx := rig.Ctx(domain.UserOrigin(), "")
	spec := runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey}

	_, _ = rig.Api().Create(ctx, spec)
	again, err := rig.Api().Create(ctx, spec)

	require.NoError(t, err)
	require.Len(t, rig.Made, 1)
	require.Equal(t, string(threadtest.RigMinted), again.Ok)
}

func TestThreadsCreateWithADivergingReplayIsInvalid(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	ctx := rig.Ctx(domain.UserOrigin(), "")
	_, _ = rig.Api().Create(ctx, runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey})
	prompt := "other"

	result, err := rig.Api().Create(ctx, runtime.ThreadSpec{SpaceId: foldertest.SpaceID, Folder: threadtest.RigFolderKey, Prompt: &prompt})

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorInvalid{Value: "replay diverged"}, threadtest.FailedWith(t, result))
}

type testThreadsMoveCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	thread  domain.ThreadID
	target  string
	arrange func(*threadtest.ThreadsRig)
	prepare *string
	values  *string
	want    runtime.Error
	moves   []threadtest.RigMove
}

func TestThreadsMove(t *testing.T) {
	prepare := "cut"
	values := `{"branch":"x"}`
	notMovable := wantRefused("only the call's own thread or one this extension created")
	tests := []testThreadsMoveCase{
		{
			name:   "the call's own thread",
			origin: foldertest.UserOrigin, thread: threadtest.RigThread, target: threadtest.RigFolderKey,
			moves: []threadtest.RigMove{{Thread: threadtest.RigThread, Key: threadtest.RigFolderKey}},
		},
		{
			name:    "a thread it created, with a prepare action",
			origin:  foldertest.AgentOrigin,
			target:  threadtest.RigFolderKey,
			arrange: func(r *threadtest.ThreadsRig) { r.Created[threadtest.RigOther] = true },
			prepare: &prepare, values: &values,
			moves: []threadtest.RigMove{{Thread: threadtest.RigOther, Key: threadtest.RigFolderKey, Prepare: "cut", PrepareValues: json.RawMessage(values)}},
		},
		{
			name:    "a key its owner will create, with a prepare action",
			origin:  foldertest.UserOrigin,
			thread:  threadtest.RigThread,
			target:  "wt:/new",
			prepare: &prepare, values: &values,
			moves: []threadtest.RigMove{{Thread: threadtest.RigThread, Key: "wt:/new", Prepare: "cut", PrepareValues: json.RawMessage(values)}},
		},
		{
			name:   "a thread of someone else",
			origin: foldertest.UserOrigin, target: threadtest.RigFolderKey,
			arrange: func(r *threadtest.ThreadsRig) { r.Know(threadtest.RigOther) },
			want:    notMovable,
		},
		{
			name:   "a thread a handoff names, inside migrate",
			origin: migrateOriginOf, target: threadtest.RigFolderKey,
			arrange: func(r *threadtest.ThreadsRig) { r.Handoffs[threadtest.RigOther] = true },
			moves:   []threadtest.RigMove{{Thread: threadtest.RigOther, Key: threadtest.RigFolderKey}},
		},
		{
			name:   "a thread a handoff names, outside migrate",
			origin: foldertest.UserOrigin, target: threadtest.RigFolderKey,
			arrange: func(r *threadtest.ThreadsRig) { r.Handoffs[threadtest.RigOther] = true },
			want:    notMovable,
		},
		{
			name:   "an event chain that is not migrate",
			origin: foldertest.EventOrigin, thread: threadtest.RigThread, target: threadtest.RigFolderKey,
			want: wantRefused("agents:start needs a call chain rooted in a user or agent action"),
		},
		{
			name:   "a folder it does not own",
			origin: foldertest.UserOrigin, thread: threadtest.RigThread, target: "wt:/other",
			want: runtime.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsMoveCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Know(threadtest.RigThread)
	rig.Know(threadtest.RigOther)
	if tt.arrange != nil {
		tt.arrange(rig)
	}

	result, err := rig.Api().Move(rig.Ctx(tt.origin(t), tt.thread), movedThread(tt.thread), tt.target, tt.prepare, tt.values)

	require.NoError(t, err)
	require.Equal(t, tt.moves, rig.Moves)
	if tt.want != nil {
		require.Equal(t, tt.want, threadtest.FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}

func movedThread(
	call domain.ThreadID,
) string {
	if call != "" {
		return string(call)
	}
	return string(threadtest.RigOther)
}

func TestThreadsMoveReportsAMissingThread(t *testing.T) {
	rig := threadtest.NewThreadsRig()

	result, err := rig.Api().Move(rig.Ctx(domain.UserOrigin(), ""), string(threadtest.RigThread), threadtest.RigFolderKey, nil, nil)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorNotFound{Value: "thread " + string(threadtest.RigThread)}, threadtest.FailedWith(t, result))
	require.Empty(t, rig.Moves)
}
