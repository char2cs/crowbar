package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestProject_ReportsAWriteThatTheDatabaseRefuses(t *testing.T) {
	events, err := eventstore.NewEventStore(filepath.Join(t.TempDir(), "unmigrated.db"))
	require.NoError(t, err)
	ctx := context.Background()

	err = events.Atomically(ctx, func(tx models.Tx) error {
		return store.Project(ctx, tx, models.Event[store.Aggregate]{
			Version:   1,
			Aggregate: store.NewAggregate(testSpace),
		})
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no such table")
}
