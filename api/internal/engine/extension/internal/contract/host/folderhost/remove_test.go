package folderhost_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func workAExists() func(*foldertest.World) {
	return foldertest.WithResolves(map[string]string{"/work/a": "/work/a"})
}

func TestFoldersRemoveRule(t *testing.T) {
	guarded := foldertest.Refused("only the user or the prepare action that made this folder removes it now")
	leased := foldertest.Refused("folder is under another call's lease")
	ready := foldertest.StoredFolder(foldertest.RepoKey, "/work/a", folder.Ready(), "")
	failed := foldertest.StoredFolder(foldertest.RepoKey, "", folder.Failed("boom"), "")
	busyElsewhere := foldertest.StoredFolder(foldertest.RepoKey, "", folder.Busy("other-op"), "")
	tests := []struct {
		name    string
		arrange []func(*foldertest.World)
		origin  func(*testing.T) domain.Origin
		want    runtime.Error
		removed int
	}{
		{
			name:    "a ready folder whose path is gone, from an event",
			arrange: []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, "/work/gone", folder.Ready(), ""))},
			origin:  foldertest.EventOrigin,
			removed: 1,
		},
		{name: "a ready folder with a path that exists, from the user", arrange: []func(*foldertest.World){withFolders(ready), workAExists()}, origin: foldertest.UserOrigin, removed: 1},
		{name: "a ready folder with a path that exists, from an agent", arrange: []func(*foldertest.World){withFolders(ready), workAExists()}, origin: foldertest.AgentOrigin, want: guarded},
		{
			name:    "that folder inside the prepare that upserted it",
			arrange: []func(*foldertest.World){withFolders(ready), workAExists(), withPrepare(foldertest.RepoKey)},
			origin:  foldertest.EventOrigin,
			removed: 1,
		},
		{name: "a failed folder from an event", arrange: []func(*foldertest.World){withFolders(failed)}, origin: foldertest.EventOrigin, want: guarded},
		{name: "a failed folder from the user", arrange: []func(*foldertest.World){withFolders(failed)}, origin: foldertest.UserOrigin, removed: 1},
		{
			name:    "a busy folder under another call's lease, whatever the origin",
			arrange: []func(*foldertest.World){withFolders(busyElsewhere), foldertest.WithOpenOperation()},
			origin:  foldertest.UserOrigin,
			want:    leased,
		},
		{name: "a busy folder with no operation open in this call", arrange: []func(*foldertest.World){withFolders(busyElsewhere)}, origin: foldertest.UserOrigin, want: leased},
		{
			name:    "a busy folder under this call's own lease, from the user",
			arrange: []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, "", folder.Busy(foldertest.OpenedOp), "")), foldertest.WithOpenOperation()},
			origin:  foldertest.UserOrigin,
			removed: 1,
		},
		{
			name:    "a folder whose path exists and that holds threads",
			arrange: []func(*foldertest.World){withFolders(ready), workAExists(), withThreads(threadview.ThreadInfo{ID: foldertest.ThreadOne})},
			origin:  foldertest.UserOrigin,
			want:    runtime.ErrorInvalid{Value: "invalid: folder still holds threads: delete them first"},
		},
		{
			name:    "a folder whose path is gone that holds threads",
			arrange: []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, "/work/gone", folder.Ready(), "")), withThreads(threadview.ThreadInfo{ID: foldertest.ThreadOne})},
			origin:  foldertest.UserOrigin,
			removed: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld().Arrange(tt.arrange...)

			result, err := w.Api().Remove(w.Ctx(t, tt.origin(t), nil), foldertest.SpaceID, foldertest.RepoKey)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, w.Removes, tt.removed)
		})
	}
}

func TestFoldersRemoveOfAMissingFolderIsForwarded(t *testing.T) {
	w := foldertest.NewWorld()

	result, err := w.Api().Remove(w.UserCtx(t), foldertest.SpaceID, foldertest.RepoKey)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, []model.FolderKey{foldertest.RepoKey}, w.Removes)
}

func TestFoldersRemoveReportsAStoreFailure(t *testing.T) {
	w := foldertest.NewWorld()
	w.RemoveErr = fault.Failed{Reason: "disk"}

	result, err := w.Api().Remove(w.UserCtx(t), foldertest.SpaceID, foldertest.RepoKey)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorFailed{Value: "contract: folders remove repo:/work/a: failed: disk"}, foldertest.WiredError(t, result.Err))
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
	atAllocated := withFolders(foldertest.StoredFolder(foldertest.RepoKey, foldertest.Allocated, folder.Ready(), ""))
	tests := []struct {
		name     string
		arrange  []func(*foldertest.World)
		patterns []string
		storeErr error
		want     runtime.Error
		applied  int
	}{
		{name: "a folder at an allocated path", arrange: []func(*foldertest.World){atAllocated}, patterns: []string{"node_modules/", "*.log"}, applied: 1},
		{
			name:     "a path under an allocated directory",
			arrange:  []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, foldertest.Allocated+"/sub", folder.Ready(), ""))},
			patterns: []string{"a"},
			applied:  1,
		},
		{
			name:     "a path covered by an fs grant",
			arrange:  []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, "/work/a", folder.Ready(), "")), withGranted("/work/a")},
			patterns: []string{"a"},
			applied:  1,
		},
		{name: "an empty list clears", arrange: []func(*foldertest.World){atAllocated}, applied: 1},
		{
			name:     "a path neither allocated nor granted",
			arrange:  []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, "/work/a", folder.Ready(), ""))},
			patterns: []string{"a"},
			want:     foldertest.Refused("ignore patterns need a folder path the extension allocated or may reach"),
		},
		{
			name:     "a folder with no path",
			arrange:  []func(*foldertest.World){withFolders(foldertest.StoredFolder(foldertest.RepoKey, "", folder.Ready(), ""))},
			patterns: []string{"a"},
			want:     foldertest.Refused("ignore patterns need a folder with a path"),
		},
		{name: "a folder that does not exist", patterns: []string{"a"}, want: runtime.ErrorNotFound{Value: "not found: folder repo:/work/a"}},
		{
			name:     "too many patterns",
			arrange:  []func(*foldertest.World){atAllocated},
			patterns: make([]string, ceiling.MaxIgnorePatternsPerFolder+1),
			want:     runtime.ErrorInvalid{Value: "invalid: ignore list exceeds 1000 patterns"},
		},
		{
			name:     "a pattern over one kibibyte",
			arrange:  []func(*foldertest.World){atAllocated},
			patterns: []string{strings.Repeat("a", ceiling.MaxIgnorePatternBytes+1)},
			want:     runtime.ErrorInvalid{Value: "invalid: ignore pattern exceeds 1024 bytes"},
		},
		{
			name:     "a list over sixty-four kibibytes",
			arrange:  []func(*foldertest.World){atAllocated},
			patterns: repeated(ceiling.MaxIgnorePatternBytes, ceiling.MaxIgnorePatternsBytes/ceiling.MaxIgnorePatternBytes+1),
			want:     runtime.ErrorInvalid{Value: "invalid: ignore list exceeds 65536 bytes"},
		},
		{
			name:     "the store fails",
			arrange:  []func(*foldertest.World){atAllocated},
			patterns: []string{"a"},
			storeErr: fault.Failed{Reason: "disk"},
			want:     runtime.ErrorFailed{Value: "contract: folders set-ignore-patterns repo:/work/a: failed: disk"},
			applied:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld().Arrange(tt.arrange...)
			w.IgnoreErr = tt.storeErr

			result, err := w.Api().SetIgnorePatterns(w.UserCtx(t), foldertest.SpaceID, foldertest.RepoKey, tt.patterns)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, w.Ignores, tt.applied)
		})
	}
}
