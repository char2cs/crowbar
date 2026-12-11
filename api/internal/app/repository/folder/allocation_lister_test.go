package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type processAllocations interface {
	Allocated(ctx context.Context, extension domain.ExtensionID, spaceID string) ([]string, error)
}

var _ processAllocations = (*folder.AllocationLister)(nil)

func TestAllocationLister_ListsOnlyThePairsOwnPaths(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	require.NoError(t, repo.RegisterAllocation(ctx, space, extension, "/a/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, space, extension, "/b/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, space, "flow", "/c/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, other, extension, "/d/wt"))

	tests := []struct {
		name      string
		extension domain.ExtensionID
		space     string
		want      []string
	}{
		{"extension in its space", extension, space, []string{"/a/wt", "/b/wt"}},
		{"other extension", "flow", space, []string{"/c/wt"}},
		{"other space", extension, other, []string{"/d/wt"}},
		{"nothing allocated", "none", space, nil},
		{"unknown space", extension, "space-9", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.Allocations().Allocated(ctx, tt.extension, tt.space)

			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}
