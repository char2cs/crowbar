package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestRevisionRow_TracksEachSpaceSeparately(t *testing.T) {
	f := open(t)
	for space, version := range map[string]int64{"a": 3, "b": 9} {
		empty := store.NewAggregate(space)
		require.NoError(t, f.project(t, empty, empty, version))
	}

	a, err := f.store.Get(context.Background(), "a")
	require.NoError(t, err)
	b, err := f.store.Get(context.Background(), "b")
	require.NoError(t, err)

	assert.Equal(t, []int64{3, 9}, []int64{a.Rev, b.Rev})
}
