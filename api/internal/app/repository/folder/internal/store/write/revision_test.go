package write_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

func TestProject_RecordsTheEventVersionAsTheSpaceRev(t *testing.T) {
	f := Open(t)
	empty := ledger.NewAggregate(TestSpace)

	for _, version := range []int64{1, 2, 7} {
		require.NoError(t, f.Project(t, empty, empty, version))

		snapshot, err := f.Store.Get(context.Background(), TestSpace)

		require.NoError(t, err)
		assert.Equal(t, version, snapshot.Rev)
	}
}
