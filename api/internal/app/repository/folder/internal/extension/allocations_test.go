package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	extensionengine "github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ = extensionengine.FolderPorts{Allocated: (*extension.Allocations)(nil)}

func TestAllocationLister_ListsOnlyThePairsOwnPaths(t *testing.T) {
	ctx := context.Background()
	repo := Open(t, Roots{})
	require.NoError(t, repo.RegisterAllocation(ctx, Space, Extension, "/a/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, Space, Extension, "/b/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, Space, "flow", "/c/wt"))
	require.NoError(t, repo.RegisterAllocation(ctx, Other, Extension, "/d/wt"))

	tests := []struct {
		name      string
		extension domainextension.ID
		space     string
		want      []string
	}{
		{"extension in its space", Extension, Space, []string{"/a/wt", "/b/wt"}},
		{"other extension", "flow", Space, []string{"/c/wt"}},
		{"other space", Extension, Other, []string{"/d/wt"}},
		{"nothing allocated", "none", Space, nil},
		{"unknown space", Extension, "space-9", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.Extension.Allocations.Allocated(ctx, tt.extension, tt.space)

			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}
