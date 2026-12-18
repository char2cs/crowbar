package record_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	storerecord "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func TestAllocationRecord_ScopesAPathToItsSpace(t *testing.T) {
	f := spy.Open(t)
	ctx := context.Background()
	mine := storerecord.AllocationRecord{Space: spy.TestSpace, Path: "/shared", Extension: "git"}
	theirs := storerecord.AllocationRecord{Space: "other", Path: "/shared", Extension: "git"}
	for _, record := range []storerecord.AllocationRecord{mine, theirs} {
		aggregate := ledger.NewAggregate(record.Space)
		aggregate.Allocations = []storerecord.AllocationRecord{record}
		require.NoError(t, f.Project(t, ledger.NewAggregate(record.Space), aggregate, 1))
	}

	snapshot, err := f.Store.Get(ctx, spy.TestSpace)

	require.NoError(t, err)
	assert.Equal(t, []storerecord.AllocationRecord{mine}, snapshot.Allocations)
}
