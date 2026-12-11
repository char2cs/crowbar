package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	extensionengine "github.com/char2cs/crowbar/api/internal/engine/extension"
	extensionport "github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

var (
	_ extensionport.PathAllocator = (*folder.ExtensionPaths)(nil)
	_                             = extensionengine.FolderPorts{Allocations: (*folder.ExtensionPaths)(nil), Allocated: (*folder.AllocationLister)(nil)}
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
