package folder_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	extensionengine "github.com/char2cs/crowbar/api/internal/engine/extension"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var (
	_ extensionfolder.PathAllocator = (*folder.ExtensionPaths)(nil)
	_                               = extensionengine.FolderPorts{Allocations: (*folder.ExtensionPaths)(nil)}
)

func TestExtensionPaths_AllocatePathIsIdempotentPerRetryKey(t *testing.T) {
	tests := []struct {
		name  string
		retry domainfolder.Key
		same  bool
	}{
		{"the same key replays the path", "call-1", true},
		{"another key allocates another", "call-2", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			paths := folder.NewExtensionPaths(open(t))
			first, err := paths.AllocatePath(ctx, extension, space, "feat", "call-1")
			require.NoError(t, err)

			again, err := paths.AllocatePath(ctx, extension, space, "feat", tc.retry)

			require.NoError(t, err)
			assert.Equal(t, tc.same, first == again)
		})
	}
}

func TestExtensionPaths_Allocated(t *testing.T) {
	ctx := context.Background()
	paths := folder.NewExtensionPaths(open(t))
	mine, err := paths.AllocatePath(ctx, extension, space, "feat", "call-1")
	require.NoError(t, err)
	tests := []struct {
		name  string
		owner domain.ExtensionID
		space string
		path  string
		want  bool
	}{
		{"the owner's allocation", extension, space, mine, true},
		{"another extension", "flow", space, mine, false},
		{"another space", extension, other, mine, false},
		{"a path never allocated", extension, space, "/elsewhere", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := paths.Allocated(ctx, tc.owner, tc.space, tc.path)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestExtensionPaths_AllocatePathKeepsHintsDistinctOnDisk(t *testing.T) {
	type call struct {
		space string
		hint  string
		retry domainfolder.Key
	}
	tests := []struct {
		name   string
		first  call
		second call
	}{
		{"hints differing only by case", call{space, "Feat", "call-1"}, call{space, "feat", "call-2"}},
		{"the same hint in another space", call{space, "feat", "call-1"}, call{other, "feat", "call-2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			paths := folder.NewExtensionPaths(open(t))
			first, err := paths.AllocatePath(ctx, extension, tc.first.space, tc.first.hint, tc.first.retry)
			require.NoError(t, err)

			second, err := paths.AllocatePath(ctx, extension, tc.second.space, tc.second.hint, tc.second.retry)

			require.NoError(t, err)
			assert.False(t, strings.EqualFold(first, second))
		})
	}
}
