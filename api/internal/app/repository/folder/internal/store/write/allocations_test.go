package write_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func TestProject_KeepsTheFirstOwnerOfAnAllocatedPath(t *testing.T) {
	f := spy.Open(t)
	first := record.AllocationRecord{Space: spy.TestSpace, Path: "/a/git/feat.1", Extension: "git"}
	second := record.AllocationRecord{Space: spy.TestSpace, Path: "/a/git/feat.2", Extension: "git"}
	stolen := record.AllocationRecord{Space: spy.TestSpace, Path: "/a/git/feat.1", Extension: "other"}
	one := ledger.NewAggregate(spy.TestSpace)
	one.Allocations = []record.AllocationRecord{first}
	two := one
	two.Allocations = []record.AllocationRecord{first, second, stolen}
	require.NoError(t, f.Project(t, ledger.NewAggregate(spy.TestSpace), one, 1))
	require.NoError(t, f.Project(t, one, two, 2))

	snapshot, err := f.Store.Get(context.Background(), spy.TestSpace)

	require.NoError(t, err)
	assert.Equal(t, []record.AllocationRecord{first, second}, snapshot.Allocations)
}
