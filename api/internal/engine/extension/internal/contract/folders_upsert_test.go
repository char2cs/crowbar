package contract_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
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

func ownedFolders(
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
			w := newWorld().arrange(withFolders(ownedFolders(tt.count)...))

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
