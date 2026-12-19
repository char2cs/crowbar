package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	extensionengine "github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ = extensionengine.FolderPorts{Allocated: (*extension.Allocations)(nil)}

func TestAllocationLister_ListsOnlyThePairsOwnPaths(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Open(t)
	require.NoError(t, repo.RegisterAllocation(ctx, fixture.Space, fixture.Extension, "/a/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, fixture.Space, fixture.Extension, "/b/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, fixture.Space, "flow", "/c/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, fixture.Other, fixture.Extension, "/d/wt"))

	tests := []struct {
		name      string
		extension domainextension.ID
		space     string
		want      []string
	}{
		{"extension in its space", fixture.Extension, fixture.Space, []string{"/a/wt", "/b/wt"}},
		{"other extension", "flow", fixture.Space, []string{"/c/wt"}},
		{"other space", fixture.Extension, fixture.Other, []string{"/d/wt"}},
		{"nothing allocated", "none", fixture.Space, nil},
		{"unknown space", fixture.Extension, "space-9", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extension.NewAllocations(repo).Allocated(ctx, tt.extension, tt.space)

			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}
