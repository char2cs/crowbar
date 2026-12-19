package threadhost_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"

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
			origin: UserOrigin,
			spec:   runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey},
			made:   []threadview.ThreadSpec{{SpaceID: SpaceID, Folder: RigFolderKey}},
		},
		{
			name:   "a prompt and provider reach the Threads port",
			origin: UserOrigin,
			spec:   runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey, Prompt: &prompt, Provider: &provider},
			made:   []threadview.ThreadSpec{{SpaceID: SpaceID, Folder: RigFolderKey, Prompt: prompt, Provider: provider}},
		},
		{
			name:    "an agent call carries its chain one hop on",
			origin:  AgentOrigin,
			thread:  RigThread,
			depth:   2,
			spec:    runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey},
			carried: 3,
			made:    []threadview.ThreadSpec{{SpaceID: SpaceID, Folder: RigFolderKey}},
		},
		{
			name:    "the fourth hop is the last",
			origin:  AgentOrigin,
			thread:  RigThread,
			depth:   3,
			spec:    runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey},
			carried: 4,
			made:    []threadview.ThreadSpec{{SpaceID: SpaceID, Folder: RigFolderKey}},
		},
		{
			name:   "a fifth hop is a loop",
			origin: AgentOrigin,
			thread: RigThread,
			depth:  4,
			spec:   runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey},
			want:   loop,
		},
		{name: "an event chain is refused", origin: EventOrigin, spec: runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey}, want: startsOnly},
		{name: "a page chain is refused", origin: pageOrigin, spec: runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey}, want: startsOnly},
		{
			name:   "a folder it does not own is invalid",
			origin: UserOrigin,
			spec:   runtime.ThreadSpec{SpaceId: SpaceID, Folder: "wt:/other"},
			want:   runtime.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
		{
			name:   "no Space is invalid",
			origin: UserOrigin,
			spec:   runtime.ThreadSpec{Folder: RigFolderKey},
			want:   runtime.ErrorInvalid{Value: "a Space is required"},
		},
		{
			name:    "a port failure is the guest's failure",
			origin:  UserOrigin,
			spec:    runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey},
			failure: AssertErr("runner gone"),
			want:    runtime.ErrorFailed{Value: "contract: threads create: runner gone"},
			made:    []threadview.ThreadSpec{{SpaceID: SpaceID, Folder: RigFolderKey}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsCreateCase) run(t *testing.T) {
	rig := NewThreadsRig()
	rig.Depths[RigThread] = tt.depth
	rig.Failure = tt.failure
	api := rig.Api()

	result, err := api.Create(rig.Ctx(tt.origin(t), tt.thread), tt.spec)

	require.NoError(t, err)
	require.Equal(t, tt.made, rig.Made)
	if tt.want != nil {
		require.Equal(t, tt.want, FailedWith(t, result))
		return
	}
	require.False(t, result.Failed)
	require.Equal(t, string(RigMinted), result.Ok)
	require.True(t, rig.Created[RigMinted])
	require.Equal(t, tt.carried, rig.Carried[RigMinted])
}

func TestThreadsCreateKeepsTwoCreatesOfOneCall(t *testing.T) {
	rig := NewThreadsRig()
	api := rig.Api()
	ctx := rig.Ctx(domain.UserOrigin(), "")
	spec := runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey}

	first, _ := api.Create(ctx, spec)
	second, _ := api.Create(ctx, spec)

	require.Len(t, rig.Made, 2)
	require.Equal(t, string(RigMinted), first.Ok)
	require.Equal(t, string(RigMinted), second.Ok)
}

func TestThreadsCreateReplaysARerunWithTheSameKey(t *testing.T) {
	rig := NewThreadsRig()
	ctx := rig.Ctx(domain.UserOrigin(), "")
	spec := runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey}

	_, _ = rig.Api().Create(ctx, spec)
	again, err := rig.Api().Create(ctx, spec)

	require.NoError(t, err)
	require.Len(t, rig.Made, 1)
	require.Equal(t, string(RigMinted), again.Ok)
}

func TestThreadsCreateWithADivergingReplayIsInvalid(t *testing.T) {
	rig := NewThreadsRig()
	ctx := rig.Ctx(domain.UserOrigin(), "")
	_, _ = rig.Api().Create(ctx, runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey})
	prompt := "other"

	result, err := rig.Api().Create(ctx, runtime.ThreadSpec{SpaceId: SpaceID, Folder: RigFolderKey, Prompt: &prompt})

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorInvalid{Value: "replay diverged"}, FailedWith(t, result))
}

type testThreadsMoveCase struct {
	name    string
	origin  func(*testing.T) domain.Origin
	thread  domain.ThreadID
	target  string
	arrange func(*threadsRig)
	prepare *string
	values  *string
	want    runtime.Error
	moves   []rigMove
}

func TestThreadsMove(t *testing.T) {
	prepare := "cut"
	values := `{"branch":"x"}`
	notMovable := wantRefused("only the call's own thread or one this extension created")
	tests := []testThreadsMoveCase{
		{
			name:   "the call's own thread",
			origin: UserOrigin, thread: RigThread, target: RigFolderKey,
			moves: []rigMove{{Thread: RigThread, Key: RigFolderKey}},
		},
		{
			name:    "a thread it created, with a prepare action",
			origin:  AgentOrigin,
			target:  RigFolderKey,
			arrange: func(r *threadsRig) { r.Created[RigOther] = true },
			prepare: &prepare, values: &values,
			moves: []rigMove{{Thread: RigOther, Key: RigFolderKey, Prepare: "cut", PrepareValues: json.RawMessage(values)}},
		},
		{
			name:    "a key its owner will create, with a prepare action",
			origin:  UserOrigin,
			thread:  RigThread,
			target:  "wt:/new",
			prepare: &prepare, values: &values,
			moves: []rigMove{{Thread: RigThread, Key: "wt:/new", Prepare: "cut", PrepareValues: json.RawMessage(values)}},
		},
		{
			name:   "a thread of someone else",
			origin: UserOrigin, target: RigFolderKey,
			arrange: func(r *threadsRig) { r.Know(RigOther) },
			want:    notMovable,
		},
		{
			name:   "a thread a handoff names, inside migrate",
			origin: migrateOriginOf, target: RigFolderKey,
			arrange: func(r *threadsRig) { r.Handoffs[RigOther] = true },
			moves:   []rigMove{{Thread: RigOther, Key: RigFolderKey}},
		},
		{
			name:   "a thread a handoff names, outside migrate",
			origin: UserOrigin, target: RigFolderKey,
			arrange: func(r *threadsRig) { r.Handoffs[RigOther] = true },
			want:    notMovable,
		},
		{
			name:   "an event chain that is not migrate",
			origin: EventOrigin, thread: RigThread, target: RigFolderKey,
			want: wantRefused("agents:start needs a call chain rooted in a user or agent action"),
		},
		{
			name:   "a folder it does not own",
			origin: UserOrigin, thread: RigThread, target: "wt:/other",
			want: runtime.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsMoveCase) run(t *testing.T) {
	rig := NewThreadsRig()
	rig.Know(RigThread)
	rig.Know(RigOther)
	if tt.arrange != nil {
		tt.arrange(rig)
	}

	result, err := rig.Api().Move(rig.Ctx(tt.origin(t), tt.thread), movedThread(tt.thread), tt.target, tt.prepare, tt.values)

	require.NoError(t, err)
	require.Equal(t, tt.moves, rig.Moves)
	if tt.want != nil {
		require.Equal(t, tt.want, FailedWith(t, result))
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
	return string(RigOther)
}

func TestThreadsMoveReportsAMissingThread(t *testing.T) {
	rig := NewThreadsRig()

	result, err := rig.Api().Move(rig.Ctx(domain.UserOrigin(), ""), string(RigThread), RigFolderKey, nil, nil)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorNotFound{Value: "thread " + string(RigThread)}, FailedWith(t, result))
	require.Empty(t, rig.Moves)
}
