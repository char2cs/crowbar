package folderhost_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/spacehost"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func withFolders(
	stored ...folder.Folder,
) func(*worldFake) {
	return func(w *worldFake) { w.Folders = stored }
}

func withThreads(
	held ...threadview.ThreadInfo,
) func(*worldFake) {
	return func(w *worldFake) { w.Threads = held }
}

func withGranted(
	path string,
) func(*worldFake) {
	return func(w *worldFake) { w.Granted[path] = true }
}

func withPrepare(
	created model.FolderKey,
) func(*worldFake) {
	return func(w *worldFake) {
		w.Prepare = true
		w.CreatedFolders[created] = true
	}
}

func withCreatedThread(
	id domain.ThreadID,
) func(*worldFake) {
	return func(w *worldFake) { w.CreatedThreads[id] = true }
}

func TestFoldersAreAnImportsMember(t *testing.T) {
	w := NewWorld()

	imports := runtime.Host{Folders: w.Api(), Spaces: spacehost.New(NewSpaceReader(w))}

	require.NotNil(t, imports.Folders)
	require.NotNil(t, imports.Spaces)
}

func TestFoldersNeedACallContext(t *testing.T) {
	w := NewWorld()

	result, err := w.Api().Remove(context.Background(), SpaceID, RepoKey)

	require.NoError(t, err)
	require.IsType(t, runtime.ErrorFailed{}, WiredError(t, result.Err))
}

func retrying(
	key model.FolderKey,
) func(*model.Context) {
	return func(built *model.Context) { built.RetryOf = key }
}

func allocateEach(
	t *testing.T,
	w *worldFake,
	edit func(*model.Context),
	hints []string,
) (
	results []runtime.Result[string, runtime.Error],
) {
	t.Helper()
	ctx := w.Ctx(t, domain.UserOrigin(), edit)
	for _, hint := range hints {
		result, err := w.Api().AllocatePath(ctx, SpaceID, hint)
		require.NoError(t, err)
		results = append(results, result)
	}
	return results
}

func TestFoldersAllocatePath(t *testing.T) {
	tests := []struct {
		name  string
		hints []string
		retry model.FolderKey
		want  []allocateCall
	}{
		{name: "one fresh path", hints: []string{"feat"}, want: []allocateCall{{Hint: "feat"}}},
		{name: "a retry names the folder it repairs", hints: []string{"feat"}, retry: RepoKey, want: []allocateCall{{Hint: "feat", RetryOf: RepoKey}}},
		{name: "two writes in one call both run", hints: []string{"a", "b"}, want: []allocateCall{{Hint: "a"}, {Hint: "b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()

			results := allocateEach(t, w, retrying(tt.retry), tt.hints)

			require.Equal(t, tt.want, w.Allocations)
			require.Equal(t, runtime.Result[string, runtime.Error]{Ok: Allocated}, results[0])
		})
	}
}

func TestFoldersAllocatePathReRun(t *testing.T) {
	tests := []struct {
		name string
		hint string
		want runtime.Result[string, runtime.Error]
	}{
		{name: "the same arguments get the first path back", hint: "feat", want: runtime.Result[string, runtime.Error]{Ok: Allocated}},
		{
			name: "different arguments diverge",
			hint: "other",
			want: runtime.Result[string, runtime.Error]{
				Err:    runtime.ErrorInvalid{Value: `contract: folders allocate-path "other": invalid: replay diverged`},
				Failed: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shared := NewContract()
			first := NewWorld()
			first.Keyed = shared.KeyedWrites(CallKey)
			allocateEach(t, first, nil, []string{"feat"})
			rerun := NewWorld()
			rerun.Keyed = shared.KeyedWrites(CallKey)

			results := allocateEach(t, rerun, nil, []string{tt.hint})

			require.Equal(t, tt.want, results[0])
			require.Len(t, first.Allocations, 1)
			require.Empty(t, rerun.Allocations)
		})
	}
}

func TestFoldersAllocatePathFailures(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want runtime.Error
	}{
		{name: "an invalid hint", err: fault.Invalid{Reason: "hint"}, want: runtime.ErrorInvalid{Value: `contract: folders allocate-path "feat": invalid: hint`}},
		{name: "a store failure", err: fault.Failed{Reason: "disk"}, want: runtime.ErrorFailed{Value: `contract: folders allocate-path "feat": failed: disk`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.AllocateErr = tt.err

			results := allocateEach(t, w, nil, []string{"feat"})

			require.Equal(t, tt.want, WiredError(t, results[0].Err))
		})
	}
}

func pngImage(
	padding int,
) (
	image []byte,
) {
	header := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	return append(bytes.Clone(header), make([]byte, padding)...)
}

func TestFoldersPutIcon(t *testing.T) {
	notImage := runtime.ErrorInvalid{Value: "invalid: icon must be an image file"}
	tests := []struct {
		name  string
		image []byte
		err   error
		want  runtime.Result[string, runtime.Error]
	}{
		{name: "a png", image: pngImage(0), want: runtime.Result[string, runtime.Error]{Ok: "image:abc"}},
		{name: "exactly two mebibytes", image: pngImage(ceiling.MaxFolderIcon - 8), want: runtime.Result[string, runtime.Error]{Ok: "image:abc"}},
		{
			name:  "over two mebibytes",
			image: pngImage(ceiling.MaxFolderIcon),
			want:  runtime.Result[string, runtime.Error]{Err: runtime.ErrorInvalid{Value: "invalid: icon exceeds 2097152 bytes"}, Failed: true},
		},
		{name: "text", image: []byte("hello"), want: runtime.Result[string, runtime.Error]{Err: notImage, Failed: true}},
		{name: "empty", want: runtime.Result[string, runtime.Error]{Err: notImage, Failed: true}},
		{
			name:  "the store fails",
			image: pngImage(0),
			err:   fault.Failed{Reason: "disk"},
			want:  runtime.Result[string, runtime.Error]{Err: runtime.ErrorFailed{Value: "contract: folders put-icon: failed: disk"}, Failed: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.IconErr = tt.err

			result, err := w.Api().PutIcon(w.UserCtx(t), tt.image)

			require.NoError(t, err)
			require.Equal(t, tt.want, result)
		})
	}
}

func TestFoldersList(t *testing.T) {
	child := StoredFolder(WorktreeKey, "/work/a/wt", folder.Failed("boom"), ThreadOne)
	child.Parent = "id-" + RepoKey
	child.Style = folder.Style{Icon: "star", Font: folder.FontMono, TitleFrom: folder.TitleFromThread, Label: "wt", Subtext: "sub", View: "view"}
	w := NewWorld()
	w.Folders = []folder.Folder{StoredFolder(RepoKey, "/work/a", folder.Ready(), ""), child}

	result, err := w.Api().List(w.UserCtx(t), SpaceID)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Len(t, result.Ok, 2)
	require.Equal(t, runtime.Folder{
		Spec: runtime.FolderSpec{
			SpaceId:   SpaceID,
			Key:       WorktreeKey,
			Parent:    Ptr(RepoKey),
			Path:      Ptr("/work/a/wt"),
			Style:     runtime.Style{Icon: "star", Font: runtime.FontMono, Label: "wt", Subtext: Ptr("sub"), TitleFrom: runtime.TitleFromThread, View: Ptr("view")},
			State:     runtime.FolderStateFailed{Value: "boom"},
			ForThread: Ptr(string(ThreadOne)),
		},
		Id:  "id-" + WorktreeKey,
		Rev: 3,
	}, result.Ok[1])
	require.Nil(t, result.Ok[0].Spec.Parent)
	require.Equal(t, runtime.FolderStateReady{}, result.Ok[0].Spec.State)
}

func TestFoldersListFailure(t *testing.T) {
	tests := []struct {
		name string
		want runtime.Error
		err  error
	}{
		{name: "store failure", err: AssertErr("disk"), want: runtime.ErrorFailed{Value: "contract: folders list space-1: disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.ListErr = tt.err

			result, err := w.Api().List(w.Ctx(t, domain.UserOrigin(), nil), SpaceID)

			require.NoError(t, err)
			require.Equal(t, tt.want, WiredError(t, result.Err))
		})
	}
}
