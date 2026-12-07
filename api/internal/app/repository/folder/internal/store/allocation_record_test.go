package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestAllocationRecord_ScopesAPathToItsSpace(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	mine := store.AllocationRecord{Space: testSpace, Path: "/shared", Extension: "git"}
	theirs := store.AllocationRecord{Space: "other", Path: "/shared", Extension: "git"}
	for _, record := range []store.AllocationRecord{mine, theirs} {
		aggregate := store.NewAggregate(record.Space)
		aggregate.Allocations = []store.AllocationRecord{record}
		require.NoError(t, f.project(t, store.NewAggregate(record.Space), aggregate, 1))
	}

	snapshot, err := f.store.Get(ctx, testSpace)

	require.NoError(t, err)
	assert.Equal(t, []store.AllocationRecord{mine}, snapshot.Allocations)
}
