package threadhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsCreateCase struct {
	name    string
	origin  func(*testing.T) event.Origin
	thread  thread.ID
	spec    wittypes.ThreadSpec
	depth   int
	failure error
	want    wittypes.Error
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
			origin: userOrigin,
			spec:   wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey},
			made:   []threadview.ThreadSpec{{SpaceID: spaceID, Folder: rigFolderKey}},
		},
		{
			name:   "a prompt and provider reach the Threads port",
			origin: userOrigin,
			spec:   wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey, Prompt: &prompt, Provider: &provider},
			made:   []threadview.ThreadSpec{{SpaceID: spaceID, Folder: rigFolderKey, Prompt: prompt, Provider: provider}},
		},
		{
			name:    "an agent call carries its chain one hop on",
			origin:  agentOrigin,
			thread:  rigThread,
			depth:   2,
			spec:    wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey},
			carried: 3,
			made:    []threadview.ThreadSpec{{SpaceID: spaceID, Folder: rigFolderKey}},
		},
		{
			name:    "the fourth hop is the last",
			origin:  agentOrigin,
			thread:  rigThread,
			depth:   3,
			spec:    wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey},
			carried: 4,
			made:    []threadview.ThreadSpec{{SpaceID: spaceID, Folder: rigFolderKey}},
		},
		{
			name:   "a fifth hop is a loop",
			origin: agentOrigin,
			thread: rigThread,
			depth:  4,
			spec:   wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey},
			want:   loop,
		},
		{name: "an event chain is refused", origin: eventOrigin, spec: wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey}, want: startsOnly},
		{name: "a page chain is refused", origin: pageOrigin, spec: wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey}, want: startsOnly},
		{
			name:   "a folder it does not own is invalid",
			origin: userOrigin,
			spec:   wittypes.ThreadSpec{SpaceId: spaceID, Folder: "wt:/other"},
			want:   wittypes.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
		{
			name:   "no Space is invalid",
			origin: userOrigin,
			spec:   wittypes.ThreadSpec{Folder: rigFolderKey},
			want:   wittypes.ErrorInvalid{Value: "a Space is required"},
		},
		{
			name:    "a port failure is the guest's failure",
			origin:  userOrigin,
			spec:    wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey},
			failure: assertErr("runner gone"),
			want:    wittypes.ErrorFailed{Value: "contract: threads create: runner gone"},
			made:    []threadview.ThreadSpec{{SpaceID: spaceID, Folder: rigFolderKey}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsCreateCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.depths[rigThread] = tt.depth
	rig.failure = tt.failure
	api := rig.api()

	result, err := api.Create(rig.ctx(tt.origin(t), tt.thread), tt.spec)

	require.NoError(t, err)
	require.Equal(t, tt.made, rig.made)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.False(t, result.Failed)
	require.Equal(t, string(rigMinted), result.Ok)
	require.True(t, rig.created[rigMinted])
	require.Equal(t, tt.carried, rig.carried[rigMinted])
}

func TestThreadsCreateKeepsTwoCreatesOfOneCall(t *testing.T) {
	rig := newThreadsRig()
	api := rig.api()
	ctx := rig.ctx(event.UserOrigin(), "")
	spec := wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey}

	first, _ := api.Create(ctx, spec)
	second, _ := api.Create(ctx, spec)

	require.Len(t, rig.made, 2)
	require.Equal(t, string(rigMinted), first.Ok)
	require.Equal(t, string(rigMinted), second.Ok)
}

func TestThreadsCreateReplaysARerunWithTheSameKey(t *testing.T) {
	rig := newThreadsRig()
	ctx := rig.ctx(event.UserOrigin(), "")
	spec := wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey}

	_, _ = rig.api().Create(ctx, spec)
	again, err := rig.api().Create(ctx, spec)

	require.NoError(t, err)
	require.Len(t, rig.made, 1)
	require.Equal(t, string(rigMinted), again.Ok)
}

func TestThreadsCreateWithADivergingReplayIsInvalid(t *testing.T) {
	rig := newThreadsRig()
	ctx := rig.ctx(event.UserOrigin(), "")
	_, _ = rig.api().Create(ctx, wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey})
	prompt := "other"

	result, err := rig.api().Create(ctx, wittypes.ThreadSpec{SpaceId: spaceID, Folder: rigFolderKey, Prompt: &prompt})

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorInvalid{Value: "replay diverged"}, failedWith(t, result))
}
