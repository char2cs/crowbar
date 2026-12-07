package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIgnoreRow_KeepsPatternOrderAndReplacesTheList(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	empty := aggregateOf(t, userFolder(t, "first"))
	first := empty
	first.Ignore = map[string][]string{"first": {"z", "a", "m"}}
	second := empty
	second.Ignore = map[string][]string{"first": {"b"}}
	third := empty
	require.NoError(t, f.project(t, empty, first, 1))
	got, err := f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Equal(t, []string{"z", "a", "m"}, got.Ignore["first"])

	require.NoError(t, f.project(t, first, second, 2))
	got, err = f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Equal(t, []string{"b"}, got.Ignore["first"])

	require.NoError(t, f.project(t, second, third, 3))
	got, err = f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Empty(t, got.Ignore)
}
