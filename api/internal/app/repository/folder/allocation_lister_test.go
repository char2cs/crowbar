package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	extensionengine "github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ = extensionengine.FolderPorts{Allocated: (*folder.AllocationLister)(nil)}

func TestAllocationLister_ListsOnlyThePairsOwnPaths(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	require.NoError(t, repo.RegisterAllocation(ctx, space, extensionName, "/a/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, space, extensionName, "/b/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, space, "flow", "/c/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, other, extensionName, "/d/wt"))

	tests := []struct {
		name      string
		extension extension.ID
		space     string
		want      []string
	}{
		{"extension in its space", extensionName, space, []string{"/a/wt", "/b/wt"}},
		{"other extension", "flow", space, []string{"/c/wt"}},
		{"other space", extensionName, other, []string{"/d/wt"}},
		{"nothing allocated", "none", space, nil},
		{"unknown space", extensionName, "space-9", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.Allocations().Allocated(ctx, tt.extension, tt.space)

			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}
