package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestProject_KeepsTheFirstOwnerOfAnAllocatedPath(t *testing.T) {
	f := open(t)
	first := store.AllocationRecord{Space: testSpace, Path: "/a/git/feat.1", Extension: "git"}
	second := store.AllocationRecord{Space: testSpace, Path: "/a/git/feat.2", Extension: "git"}
	stolen := store.AllocationRecord{Space: testSpace, Path: "/a/git/feat.1", Extension: "other"}
	one := store.NewAggregate(testSpace)
	one.Allocations = []store.AllocationRecord{first}
	two := one
	two.Allocations = []store.AllocationRecord{first, second, stolen}
	require.NoError(t, f.project(t, store.NewAggregate(testSpace), one, 1))
	require.NoError(t, f.project(t, one, two, 2))

	snapshot, err := f.store.Get(context.Background(), testSpace)

	require.NoError(t, err)
	assert.Equal(t, []store.AllocationRecord{first, second}, snapshot.Allocations)
}
