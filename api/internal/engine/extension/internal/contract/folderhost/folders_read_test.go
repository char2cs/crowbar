package folderhost_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersList(t *testing.T) {
	child := storedFolder(worktreeKey, "/work/a/wt", folder.Failed("boom"), threadOne)
	child.Parent = "id-" + repoKey
	child.Style = style.Style{Icon: "star", Font: style.FontMono, TitleFrom: style.TitleFromThread, Label: "wt", Subtext: "sub", View: "view"}
	w := newWorld()
	w.folders = []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), ""), child}

	result, err := w.api().List(w.userCtx(t), spaceID)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Len(t, result.Ok, 2)
	require.Equal(t, wittypes.Folder{
		Spec: wittypes.FolderSpec{
			SpaceId:   spaceID,
			Key:       worktreeKey,
			Parent:    ptr(repoKey),
			Path:      ptr("/work/a/wt"),
			Style:     wittypes.Style{Icon: "star", Font: wittypes.FontMono, Label: "wt", Subtext: ptr("sub"), TitleFrom: wittypes.TitleFromThread, View: ptr("view")},
			State:     wittypes.FolderStateFailed{Value: "boom"},
			ForThread: ptr(string(threadOne)),
		},
		Id:  "id-" + worktreeKey,
		Rev: 3,
	}, result.Ok[1])
	require.Nil(t, result.Ok[0].Spec.Parent)
	require.Equal(t, wittypes.FolderStateReady{}, result.Ok[0].Spec.State)
}

func TestFoldersListFailure(t *testing.T) {
	tests := []struct {
		name string
		want wittypes.Error
		err  error
	}{
		{name: "store failure", err: assertErr("disk"), want: wittypes.ErrorFailed{Value: "contract: folders list space-1: disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.listErr = tt.err

			result, err := w.api().List(w.ctx(t, event.UserOrigin(), nil), spaceID)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
		})
	}
}

func drawing(
	threadID thread.ID,
) wittypes.FolderSpec {
	spec := readySpec(repoKey, "/work/a")
	spec.ForThread = ptr(string(threadID))
	return spec
}

func TestFoldersUpsertForThreadRule(t *testing.T) {
	foreign := wittypes.ErrorInvalid{Value: "invalid: for-thread names a thread this call may not draw"}
	drawn := withFolders(storedFolder(repoKey, "/work/a", folder.Ready(), threadOne))
	tests := []struct {
		name    string
		thread  thread.ID
		arrange []func(*world)
		context func(*model.Context)
		want    wittypes.Error
	}{
		{
			name:    "the pending thread of the new-thread submit",
			thread:  threadOne,
			context: func(built *model.Context) { built.PendingThreadID = threadOne },
		},
		{name: "a thread this call created", thread: threadOne, arrange: []func(*world){withCreatedThread(threadOne)}},
		{
			name:    "the call's thread inside a prepare",
			thread:  threadOne,
			arrange: []func(*world){withPrepare(worktreeKey)},
			context: func(built *model.Context) { built.ThreadID = threadOne },
		},
		{
			name:    "the call's thread outside a prepare",
			thread:  threadOne,
			context: func(built *model.Context) { built.ThreadID = threadOne },
			want:    foreign,
		},
		{name: "a stranger", thread: threadOne, want: foreign},
		{name: "the thread the folder already holds", thread: threadOne, arrange: []func(*world){drawn}},
		{
			name:    "another thread on a folder that already draws one",
			thread:  threadTwo,
			arrange: []func(*world){drawn},
			context: func(built *model.Context) { built.PendingThreadID = threadTwo },
			want:    wittypes.ErrorInvalid{Value: "invalid: for-thread is write-once"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)

			result, err := w.api().Upsert(w.ctx(t, event.UserOrigin(), tt.context), drawing(tt.thread), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}

func TestFoldersUpsertWithoutForThreadKeepsTheDrawnThread(t *testing.T) {
	w := newWorld().arrange(withFolders(storedFolder(repoKey, "/work/a", folder.Ready(), threadOne)))

	result, err := w.api().Upsert(w.userCtx(t), readySpec(repoKey, "/work/a"), nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Empty(t, w.moves)
}

func pendingThread(
	threadID thread.ID,
) func(*model.Context) {
	return func(built *model.Context) { built.PendingThreadID = threadID }
}

func TestFoldersUpsertPlacesThreads(t *testing.T) {
	pathless := withFolders(storedFolder(repoKey, "", folder.Ready(), ""))
	both := withThreads(threadview.ThreadInfo{ID: threadOne}, threadview.ThreadInfo{ID: threadTwo})
	tests := []struct {
		name    string
		thread  thread.ID
		arrange []func(*world)
		context func(*model.Context)
		want    []moveCall
	}{
		{
			name:    "a drawn pending thread moves into its folder",
			thread:  threadOne,
			context: pendingThread(threadOne),
			want:    []moveCall{{thread: threadOne, key: repoKey}},
		},
		{
			name:    "the thread of a prepare is moved by the due move, not here",
			thread:  threadOne,
			arrange: []func(*world){withPrepare(worktreeKey)},
			context: func(built *model.Context) { built.ThreadID = threadOne },
		},
		{
			name:    "the thread a folder already holds is not moved again",
			thread:  threadOne,
			arrange: []func(*world){withFolders(storedFolder(repoKey, "/work/a", folder.Ready(), threadOne))},
			context: pendingThread(threadOne),
		},
		{
			name:    "the first path of a held folder moves every thread in it",
			arrange: []func(*world){pathless, both},
			want:    []moveCall{{thread: threadOne, key: repoKey}, {thread: threadTwo, key: repoKey}},
		},
		{
			name:    "a folder that already has a path moves nothing",
			arrange: []func(*world){withFolders(storedFolder(repoKey, "/work/a", folder.Ready(), "")), both},
		},
		{
			name:    "the drawn thread is not moved twice on a first path",
			thread:  threadOne,
			arrange: []func(*world){pathless, both},
			context: pendingThread(threadOne),
			want:    []moveCall{{thread: threadOne, key: repoKey}, {thread: threadTwo, key: repoKey}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)

			result, err := w.api().Upsert(w.ctx(t, event.UserOrigin(), tt.context), drawing(tt.thread), nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.want, w.moves)
		})
	}
}

func TestFoldersUpsertFailsWhenAMoveFails(t *testing.T) {
	w := newWorld().arrange(withFolders(storedFolder(repoKey, "", folder.Ready(), "")), withThreads(threadview.ThreadInfo{ID: threadOne}))
	w.moveErr = errors.New("busy")

	result, err := w.api().Upsert(w.userCtx(t), readySpec(repoKey, "/work/a"), nil)

	require.NoError(t, err)
	require.IsType(t, wittypes.ErrorFailed{}, wiredError(t, result.Err))
}
