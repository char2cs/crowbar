package catalog_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
)

func TestCollectionEnableAndDisable(t *testing.T) {
	collection := catalog.New(strings.Compare)
	assert.Zero(t, collection.Snapshot().Revision)

	require.NoError(t, collection.Enable(set.Entry{ID: "alpha"}))
	require.NoError(t, collection.Enable(set.Entry{ID: "beta"}))
	require.NoError(t, collection.Enable(set.Entry{ID: "alpha", Name: "Alpha"}))

	snapshot := collection.Snapshot()
	assert.Equal(t, uint64(3), snapshot.Revision)
	require.Len(t, snapshot.Entries, 2)
	assert.Equal(t, "Alpha", snapshot.Entries[0].Name)

	collection.Disable("beta")
	collection.Disable("ghost")

	snapshot = collection.Snapshot()
	assert.Equal(t, uint64(4), snapshot.Revision)
	require.Len(t, snapshot.Entries, 1)
}

func TestCollectionEnableRejects(t *testing.T) {
	tests := []struct {
		name  string
		entry set.Entry
	}{
		{"an entry without an id", set.Entry{}},
		{"an invalid contribution", set.Entry{ID: "alpha", Contributions: set.Contributions{Slots: []string{"nowhere"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			collection := catalog.New(strings.Compare)

			err := collection.Enable(tt.entry)

			require.ErrorIs(t, err, check.ErrRejected)
			assert.Zero(t, collection.Snapshot().Revision)
		})
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	collection := catalog.New(strings.Compare)
	require.NoError(t, collection.Enable(set.Entry{ID: "alpha"}))

	snapshot := collection.Snapshot()
	snapshot.Entries[0].ID = "changed"

	assert.Equal(t, "alpha", collection.Snapshot().Entries[0].ID)
}

func TestSnapshotFollowsTheGivenOrder(t *testing.T) {
	collection := catalog.New(strings.Compare)
	require.NoError(t, collection.Enable(set.Entry{ID: "beta"}))
	require.NoError(t, collection.Enable(set.Entry{ID: "alpha"}))

	snapshot := collection.Snapshot()

	require.Len(t, snapshot.Entries, 2)
	assert.Equal(t, "alpha", snapshot.Entries[0].ID)
}
