package extension_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainowned "github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

var _ = wire.FolderPorts{Allocated: (*extension.Allocations)(nil)}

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

func BenchmarkAllocatedPathsInABusySpace(b *testing.B) {
	ctx := context.Background()
	repo := Seeded(b, Roots{Space: "/work"})
	require.NoError(b, repo.RegisterAllocation(ctx, Space, Extension, "/a/wt"))
	for index := range 500 {
		id := thread.ID(fmt.Sprintf("busy-%d", index))
		require.NoError(b, repo.Place(ctx, Space, id, domainfolder.Placement{Folder: Loose}, Idle{}))
	}
	b.ReportAllocs()
	for b.Loop() {
		paths, err := repo.Extension.Allocations.Allocated(ctx, Extension, Space)
		require.NoError(b, err)
		require.Equal(b, []string{"/a/wt"}, paths)
	}
}

func TestAllocationLister_KeepsAPathAfterItsFolderIsRemoved(t *testing.T) {
	ctx := context.Background()
	repo := Seeded(t, Roots{})
	path, err := repo.Extension.Paths.AllocatePath(ctx, Extension, Space, "feat", "call-1")
	require.NoError(t, err)
	spec := domainowned.Spec{SpaceID: Space, Key: "wt", Path: path, State: domainfolder.Ready()}
	_, err = repo.Extension.Folders.Upsert(ctx, Extension, spec, 0)
	require.NoError(t, err)

	require.NoError(t, repo.Extension.Folders.Remove(ctx, Extension, Space, "wt"))

	got, err := repo.Extension.Allocations.Allocated(ctx, Extension, Space)
	require.NoError(t, err)
	assert.Contains(t, got, path)
}
