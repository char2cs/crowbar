package contract_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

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
