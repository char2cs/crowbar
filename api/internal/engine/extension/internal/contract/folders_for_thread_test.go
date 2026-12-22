package contract_test

import (
	"testing"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func drawing(
	thread thread.ID,
) wittypes.FolderSpec {
	spec := readySpec(repoKey, "/work/a")
	spec.ForThread = ptr(string(thread))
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

			result, err := w.api().Upsert(w.ctx(t, origin.UserOrigin(), tt.context), drawing(tt.thread), nil)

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
