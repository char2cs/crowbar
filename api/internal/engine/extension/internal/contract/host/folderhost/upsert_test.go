package folderhost_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFoldersUpsertWritesTheSpec(t *testing.T) {
	w := NewWorld()
	spec := ReadySpec(RepoKey, "/work/a")

	result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, RepoKey, result.Ok.Spec.Key)
	require.Equal(t, []model.FolderKey{RepoKey}, w.Recorded)
	require.Equal(t, []uint64{0}, w.UpsertRevs)
	require.Equal(t, folder.Style{Font: folder.FontText, TitleFrom: folder.TitleFromLabel, Label: RepoKey}, w.Upserts[0].Style)
}

func TestFoldersUpsertRefusals(t *testing.T) {
	tests := []struct {
		name   string
		folder []folder.Folder
		spec   func() runtime.FolderSpec
		rev    *uint64
		want   runtime.Error
	}{
		{
			name:   "stale revision",
			folder: []folder.Folder{StoredFolder(RepoKey, "/work/a", folder.Ready(), "")},
			spec:   func() runtime.FolderSpec { return ReadySpec(RepoKey, "/work/a") },
			rev:    Ptr(uint64(2)),
			want:   runtime.ErrorConflict{Value: 3},
		},
		{
			name: "revision of a folder that does not exist",
			spec: func() runtime.FolderSpec { return ReadySpec(RepoKey, "/work/a") },
			rev:  Ptr(uint64(1)),
			want: runtime.ErrorConflict{Value: 0},
		},
		{
			name: "style over one kibibyte",
			spec: func() runtime.FolderSpec {
				spec := ReadySpec(RepoKey, "/work/a")
				spec.Style.Label = strings.Repeat("x", ceiling.MaxFolderStyle+1)
				return spec
			},
			want: runtime.ErrorInvalid{Value: "invalid: folder style exceeds 1024 bytes"},
		},
		{
			name: "busy without an open operation",
			spec: func() runtime.FolderSpec {
				spec := ReadySpec(RepoKey, "/work/a")
				spec.State = runtime.FolderStateBusy{Value: "Cloning"}
				return spec
			},
			want: runtime.ErrorInvalid{Value: "invalid: a busy folder needs an open operation in its call"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.Folders = tt.folder

			result, err := w.Api().Upsert(w.UserCtx(t), tt.spec(), tt.rev)

			require.NoError(t, err)
			require.Equal(t, tt.want, WiredError(t, result.Err))
			require.Empty(t, w.Upserts)
		})
	}
}

func ownedFolders(
	count int,
) (
	stored []folder.Folder,
) {
	for index := range count {
		stored = append(stored, StoredFolder("folder-"+strconv.Itoa(index), "", folder.Ready(), ""))
	}
	return stored
}

func TestFoldersUpsertCapsTheOwnedFolders(t *testing.T) {
	tests := []struct {
		name  string
		count int
		key   string
		want  runtime.Error
	}{
		{name: "a new folder under the cap", count: ceiling.MaxOwnedFolders - 1, key: "new"},
		{name: "a new folder at the cap", count: ceiling.MaxOwnedFolders, key: "new", want: runtime.ErrorFull{}},
		{name: "an existing folder at the cap", count: ceiling.MaxOwnedFolders, key: "folder-0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld().Arrange(withFolders(ownedFolders(tt.count)...))

			result, err := w.Api().Upsert(w.UserCtx(t), ReadySpec(tt.key, "/work/a"), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}

func TestFoldersUpsertBindsBusyToTheOpenOperation(t *testing.T) {
	w := NewWorld().Arrange(WithOpenOperation())
	spec := ReadySpec(RepoKey, "/work/a")
	spec.State = runtime.FolderStateBusy{Value: "Cloning"}

	result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, folder.Busy(OpenedOp), w.Upserts[0].State)
}

func TestFoldersUpsertReturnsTheParentKey(t *testing.T) {
	w := NewWorld()
	w.Folders = []folder.Folder{StoredFolder(RepoKey, "/work/a", folder.Ready(), "")}
	spec := ReadySpec(WorktreeKey, "/work/a/wt")
	spec.Parent = Ptr(RepoKey)

	result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

	require.NoError(t, err)
	require.Equal(t, Ptr(RepoKey), result.Ok.Spec.Parent)
}

func pendingThread(
	thread domain.ThreadID,
) func(*model.Context) {
	return func(built *model.Context) { built.PendingThreadID = thread }
}

func TestFoldersUpsertPlacesThreads(t *testing.T) {
	pathless := withFolders(StoredFolder(RepoKey, "", folder.Ready(), ""))
	both := withThreads(threadview.ThreadInfo{ID: ThreadOne}, threadview.ThreadInfo{ID: ThreadTwo})
	tests := []struct {
		name    string
		thread  domain.ThreadID
		arrange []func(*worldFake)
		context func(*model.Context)
		want    []moveCall
	}{
		{
			name:    "a drawn pending thread moves into its folder",
			thread:  ThreadOne,
			context: pendingThread(ThreadOne),
			want:    []moveCall{{Thread: ThreadOne, Key: RepoKey}},
		},
		{
			name:    "the thread of a prepare is moved by the due move, not here",
			thread:  ThreadOne,
			arrange: []func(*worldFake){withPrepare(WorktreeKey)},
			context: func(built *model.Context) { built.ThreadID = ThreadOne },
		},
		{
			name:    "the thread a folder already holds is not moved again",
			thread:  ThreadOne,
			arrange: []func(*worldFake){withFolders(StoredFolder(RepoKey, "/work/a", folder.Ready(), ThreadOne))},
			context: pendingThread(ThreadOne),
		},
		{
			name:    "the first path of a held folder moves every thread in it",
			arrange: []func(*worldFake){pathless, both},
			want:    []moveCall{{Thread: ThreadOne, Key: RepoKey}, {Thread: ThreadTwo, Key: RepoKey}},
		},
		{
			name:    "a folder that already has a path moves nothing",
			arrange: []func(*worldFake){withFolders(StoredFolder(RepoKey, "/work/a", folder.Ready(), "")), both},
		},
		{
			name:    "the drawn thread is not moved twice on a first path",
			thread:  ThreadOne,
			arrange: []func(*worldFake){pathless, both},
			context: pendingThread(ThreadOne),
			want:    []moveCall{{Thread: ThreadOne, Key: RepoKey}, {Thread: ThreadTwo, Key: RepoKey}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld().Arrange(tt.arrange...)

			result, err := w.Api().Upsert(w.Ctx(t, domain.UserOrigin(), tt.context), drawing(tt.thread), nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.want, w.Moves)
		})
	}
}

func TestFoldersUpsertFailsWhenAMoveFails(t *testing.T) {
	w := NewWorld().Arrange(withFolders(StoredFolder(RepoKey, "", folder.Ready(), "")), withThreads(threadview.ThreadInfo{ID: ThreadOne}))
	w.MoveErr = errors.New("busy")

	result, err := w.Api().Upsert(w.UserCtx(t), ReadySpec(RepoKey, "/work/a"), nil)

	require.NoError(t, err)
	require.IsType(t, runtime.ErrorFailed{}, WiredError(t, result.Err))
}

func drawing(
	thread domain.ThreadID,
) runtime.FolderSpec {
	spec := ReadySpec(RepoKey, "/work/a")
	spec.ForThread = Ptr(string(thread))
	return spec
}

func TestFoldersUpsertForThreadRule(t *testing.T) {
	foreign := runtime.ErrorInvalid{Value: "invalid: for-thread names a thread this call may not draw"}
	drawn := withFolders(StoredFolder(RepoKey, "/work/a", folder.Ready(), ThreadOne))
	tests := []struct {
		name    string
		thread  domain.ThreadID
		arrange []func(*worldFake)
		context func(*model.Context)
		want    runtime.Error
	}{
		{
			name:    "the pending thread of the new-thread submit",
			thread:  ThreadOne,
			context: func(built *model.Context) { built.PendingThreadID = ThreadOne },
		},
		{name: "a thread this call created", thread: ThreadOne, arrange: []func(*worldFake){withCreatedThread(ThreadOne)}},
		{
			name:    "the call's thread inside a prepare",
			thread:  ThreadOne,
			arrange: []func(*worldFake){withPrepare(WorktreeKey)},
			context: func(built *model.Context) { built.ThreadID = ThreadOne },
		},
		{
			name:    "the call's thread outside a prepare",
			thread:  ThreadOne,
			context: func(built *model.Context) { built.ThreadID = ThreadOne },
			want:    foreign,
		},
		{name: "a stranger", thread: ThreadOne, want: foreign},
		{name: "the thread the folder already holds", thread: ThreadOne, arrange: []func(*worldFake){drawn}},
		{
			name:    "another thread on a folder that already draws one",
			thread:  ThreadTwo,
			arrange: []func(*worldFake){drawn},
			context: func(built *model.Context) { built.PendingThreadID = ThreadTwo },
			want:    runtime.ErrorInvalid{Value: "invalid: for-thread is write-once"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld().Arrange(tt.arrange...)

			result, err := w.Api().Upsert(w.Ctx(t, domain.UserOrigin(), tt.context), drawing(tt.thread), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}

func TestFoldersUpsertWithoutForThreadKeepsTheDrawnThread(t *testing.T) {
	w := NewWorld().Arrange(withFolders(StoredFolder(RepoKey, "/work/a", folder.Ready(), ThreadOne)))

	result, err := w.Api().Upsert(w.UserCtx(t), ReadySpec(RepoKey, "/work/a"), nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Empty(t, w.Moves)
}

func TestFoldersUpsertPathRule(t *testing.T) {
	outside := runtime.ErrorInvalid{Value: "invalid: folder path lies outside the Space root and the allocated directories"}
	tests := []struct {
		name    string
		path    string
		arrange []func(*worldFake)
		want    runtime.Error
	}{
		{name: "inside the Space root", path: "/work/a"},
		{name: "the Space root itself", path: "/work"},
		{name: "inside an allocated directory", path: Allocated + "/sub"},
		{name: "the allocated directory", path: Allocated},
		{name: "outside both", path: "/etc/passwd", want: outside},
		{name: "a sibling sharing the root prefix", path: "/workshop", want: outside},
		{name: "dot dot out of the root", path: "/work/../etc", want: outside},
		{name: "relative", path: "work/a", want: runtime.ErrorInvalid{Value: "invalid: folder path must be absolute"}},
		{
			name:    "a symlink inside the root pointing out",
			path:    "/work/link/x",
			arrange: []func(*worldFake){WithResolves(map[string]string{"/work/link": "/etc"})},
			want:    outside,
		},
		{
			name:    "a symlink pointing from outside into the root",
			path:    "/tmp/in/x",
			arrange: []func(*worldFake){WithResolves(map[string]string{"/tmp/in": "/work/deep"})},
		},
		{
			name:    "an unchanged path is not checked again",
			path:    "/etc/kept",
			arrange: []func(*worldFake){withFolders(StoredFolder(RepoKey, "/etc/kept", folder.Ready(), ""))},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld().Arrange(tt.arrange...)

			result, err := w.Api().Upsert(w.UserCtx(t), ReadySpec(RepoKey, tt.path), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
