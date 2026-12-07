package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

func newStoredClients(t *testing.T) store.Clients {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	clients, err := store.New(db)
	require.NoError(t, err)
	paired := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	require.NoError(t, clients.Put(context.Background(), domainclient.Client{
		ID:        "c1",
		TokenHash: "hash-laptop",
		Name:      "laptop",
		PairedAt:  paired,
		LastSeen:  paired,
	}))
	return clients
}

func TestUpdateAppliesMutationToStoredClient(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clients := newStoredClients(t)

	require.NoError(t, clients.Update(ctx, "c1", func(c *domainclient.Client) {
		c.Name = "renamed"
	}))

	got, err := clients.ByKey(ctx, "c1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "renamed", got.Name)
}

func TestUpdateReportsMissingClient(t *testing.T) {
	t.Parallel()

	clients := newStoredClients(t)
	err := clients.Update(context.Background(), "missing", func(*domainclient.Client) {})
	require.ErrorIs(t, err, store.ErrNotFound)
}

func TestByTokenHashIgnoresEmptyHash(t *testing.T) {
	t.Parallel()

	got, err := newStoredClients(t).ByTokenHash(context.Background(), "")
	require.NoError(t, err)
	assert.Nil(t, got)
}
