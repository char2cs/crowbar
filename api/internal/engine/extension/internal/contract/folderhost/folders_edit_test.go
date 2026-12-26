package folderhost_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func ptr[T any](value T) *T { return &value }

func TestFoldersUpsertWritesTheSpec(t *testing.T) {
	w := newWorld()
	spec := readySpec(repoKey, "/work/a")

	result, err := w.api().Upsert(w.userCtx(t), spec, nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, repoKey, result.Ok.Spec.Key)
	require.Equal(t, []model.FolderKey{repoKey}, w.recorded)
	require.Equal(t, []uint64{0}, w.upsertRevs)
	require.Equal(t, style.Style{Font: style.FontText, TitleFrom: style.TitleFromLabel, Label: repoKey}, w.upserts[0].Style)
}

func TestFoldersUpsertRefusals(t *testing.T) {
	tests := []struct {
		name   string
		folder []folder.Folder
		spec   func() wittypes.FolderSpec
		rev    *uint64
		want   wittypes.Error
	}{
		{
			name:   "stale revision",
			folder: []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), "")},
			spec:   func() wittypes.FolderSpec { return readySpec(repoKey, "/work/a") },
			rev:    ptr(uint64(2)),
			want:   wittypes.ErrorConflict{Value: 3},
		},
		{
			name: "revision of a folder that does not exist",
			spec: func() wittypes.FolderSpec { return readySpec(repoKey, "/work/a") },
			rev:  ptr(uint64(1)),
			want: wittypes.ErrorConflict{Value: 0},
		},
		{
			name: "style over one kibibyte",
			spec: func() wittypes.FolderSpec {
				spec := readySpec(repoKey, "/work/a")
				spec.Style.Label = strings.Repeat("x", quota.MaxFolderStyle+1)
				return spec
			},
			want: wittypes.ErrorInvalid{Value: "invalid: folder style exceeds 1024 bytes"},
		},
		{
			name: "busy without an open operation",
			spec: func() wittypes.FolderSpec {
				spec := readySpec(repoKey, "/work/a")
				spec.State = wittypes.FolderStateBusy{Value: "Cloning"}
				return spec
			},
			want: wittypes.ErrorInvalid{Value: "invalid: a busy folder needs an open operation in its call"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.folders = tt.folder

			result, err := w.api().Upsert(w.userCtx(t), tt.spec(), tt.rev)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
			require.Empty(t, w.upserts)
		})
	}
}

func OwnedFolders(
	count int,
) (
	stored []folder.Folder,
) {
	for index := range count {
		stored = append(stored, storedFolder("folder-"+strconv.Itoa(index), "", folder.Ready(), ""))
	}
	return stored
}

func TestFoldersUpsertCapsTheOwnedFolders(t *testing.T) {
	tests := []struct {
		name  string
		count int
		key   string
		want  wittypes.Error
	}{
		{name: "a new folder under the cap", count: quota.MaxOwnedFolders - 1, key: "new"},
		{name: "a new folder at the cap", count: quota.MaxOwnedFolders, key: "new", want: wittypes.ErrorFull{}},
		{name: "an existing folder at the cap", count: quota.MaxOwnedFolders, key: "folder-0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(withFolders(OwnedFolders(tt.count)...))

			result, err := w.api().Upsert(w.userCtx(t), readySpec(tt.key, "/work/a"), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}

func TestFoldersUpsertBindsBusyToTheOpenOperation(t *testing.T) {
	w := newWorld().arrange(withOpenOperation())
	spec := readySpec(repoKey, "/work/a")
	spec.State = wittypes.FolderStateBusy{Value: "Cloning"}

	result, err := w.api().Upsert(w.userCtx(t), spec, nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, folder.Busy(openedOp), w.upserts[0].State)
}

func TestFoldersUpsertReturnsTheParentKey(t *testing.T) {
	w := newWorld()
	w.folders = []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), "")}
	spec := readySpec(worktreeKey, "/work/a/wt")
	spec.Parent = ptr(repoKey)

	result, err := w.api().Upsert(w.userCtx(t), spec, nil)

	require.NoError(t, err)
	require.Equal(t, ptr(repoKey), result.Ok.Spec.Parent)
}

func TestFoldersUpsertReturnsTheRevisionLeftByPlacingItsThread(t *testing.T) {
	w := newWorld()
	w.folders = []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), "")}
	w.createdThreads["t1"] = true
	w.moved = func() {
		w.folders = []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), "t1")}
		w.folders[0].Rev = 9
	}
	spec := readySpec(repoKey, "/work/a")
	spec.ForThread = ptr("t1")

	result, err := w.api().Upsert(w.userCtx(t), spec, nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, uint64(9), result.Ok.Rev)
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
	notImage := wittypes.ErrorInvalid{Value: "invalid: icon must be an image file"}
	tests := []struct {
		name  string
		image []byte
		err   error
		want  witabi.Result[string, wittypes.Error]
	}{
		{name: "a png", image: pngImage(0), want: witabi.Result[string, wittypes.Error]{Ok: "image:abc"}},
		{name: "exactly two mebibytes", image: pngImage(quota.MaxFolderIcon - 8), want: witabi.Result[string, wittypes.Error]{Ok: "image:abc"}},
		{
			name:  "over two mebibytes",
			image: pngImage(quota.MaxFolderIcon),
			want:  witabi.Result[string, wittypes.Error]{Err: wittypes.ErrorInvalid{Value: "invalid: icon exceeds 2097152 bytes"}, Failed: true},
		},
		{name: "text", image: []byte("hello"), want: witabi.Result[string, wittypes.Error]{Err: notImage, Failed: true}},
		{name: "empty", want: witabi.Result[string, wittypes.Error]{Err: notImage, Failed: true}},
		{
			name:  "the store fails",
			image: pngImage(0),
			err:   fault.Failed{Reason: "disk"},
			want:  witabi.Result[string, wittypes.Error]{Err: wittypes.ErrorFailed{Value: "contract: folders put-icon: failed: disk"}, Failed: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.iconErr = tt.err

			result, err := w.api().PutIcon(w.userCtx(t), tt.image)

			require.NoError(t, err)
			require.Equal(t, tt.want, result)
		})
	}
}

func repeated(
	size int,
	count int,
) (
	patterns []string,
) {
	patterns = make([]string, count)
	for index := range patterns {
		patterns[index] = strings.Repeat("a", size)
	}
	return patterns
}

func TestFoldersSetIgnorePatterns(t *testing.T) {
	atAllocated := withFolders(storedFolder(repoKey, allocated, folder.Ready(), ""))
	tests := []struct {
		name     string
		arrange  []func(*world)
		patterns []string
		storeErr error
		want     wittypes.Error
		applied  int
	}{
		{name: "a folder at an allocated path", arrange: []func(*world){atAllocated}, patterns: []string{"node_modules/", "*.log"}, applied: 1},
		{
			name:     "a path under an allocated directory",
			arrange:  []func(*world){withFolders(storedFolder(repoKey, allocated+"/sub", folder.Ready(), ""))},
			patterns: []string{"a"},
			applied:  1,
		},
		{
			name:     "a path covered by an fs grant",
			arrange:  []func(*world){withFolders(storedFolder(repoKey, "/work/a", folder.Ready(), "")), withGranted("/work/a")},
			patterns: []string{"a"},
			applied:  1,
		},
		{name: "an empty list clears", arrange: []func(*world){atAllocated}, applied: 1},
		{
			name:     "a path neither allocated nor granted",
			arrange:  []func(*world){withFolders(storedFolder(repoKey, "/work/a", folder.Ready(), ""))},
			patterns: []string{"a"},
			want:     refused("ignore patterns need a folder path the extension allocated or may reach"),
		},
		{
			name:     "a folder with no path",
			arrange:  []func(*world){withFolders(storedFolder(repoKey, "", folder.Ready(), ""))},
			patterns: []string{"a"},
			want:     refused("ignore patterns need a folder with a path"),
		},
		{name: "a folder that does not exist", patterns: []string{"a"}, want: wittypes.ErrorNotFound{Value: "not found: folder repo:/work/a"}},
		{
			name:     "too many patterns",
			arrange:  []func(*world){atAllocated},
			patterns: make([]string, quota.MaxIgnorePatternsPerFolder+1),
			want:     wittypes.ErrorInvalid{Value: "invalid: ignore list exceeds 1000 patterns"},
		},
		{
			name:     "a pattern over one kibibyte",
			arrange:  []func(*world){atAllocated},
			patterns: []string{strings.Repeat("a", quota.MaxIgnorePatternBytes+1)},
			want:     wittypes.ErrorInvalid{Value: "invalid: ignore pattern exceeds 1024 bytes"},
		},
		{
			name:     "a list over sixty-four kibibytes",
			arrange:  []func(*world){atAllocated},
			patterns: repeated(quota.MaxIgnorePatternBytes, quota.MaxIgnorePatternsBytes/quota.MaxIgnorePatternBytes+1),
			want:     wittypes.ErrorInvalid{Value: "invalid: ignore list exceeds 65536 bytes"},
		},
		{
			name:     "the store fails",
			arrange:  []func(*world){atAllocated},
			patterns: []string{"a"},
			storeErr: fault.Failed{Reason: "disk"},
			want:     wittypes.ErrorFailed{Value: "contract: folders set-ignore-patterns repo:/work/a: failed: disk"},
			applied:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)
			w.ignoreErr = tt.storeErr

			result, err := w.api().SetIgnorePatterns(w.userCtx(t), spaceID, repoKey, tt.patterns)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, w.ignores, tt.applied)
		})
	}
}
