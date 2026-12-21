package contract_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func pendingThread(
	thread thread.ID,
) func(*model.Context) {
	return func(built *model.Context) { built.PendingThreadID = thread }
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

			result, err := w.api().Upsert(w.ctx(t, origin.User(), tt.context), drawing(tt.thread), nil)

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
