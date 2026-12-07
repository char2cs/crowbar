package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestProject_RecordsTheEventVersionAsTheSpaceRev(t *testing.T) {
	f := open(t)
	empty := store.NewAggregate(testSpace)

	for _, version := range []int64{1, 2, 7} {
		require.NoError(t, f.project(t, empty, empty, version))

		snapshot, err := f.store.Get(context.Background(), testSpace)

		require.NoError(t, err)
		assert.Equal(t, version, snapshot.Rev)
	}
}
