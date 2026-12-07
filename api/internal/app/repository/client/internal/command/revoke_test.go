package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

func at(offset time.Duration) time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC).Add(offset)
}

func newStoredClients(t *testing.T) store.Clients {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	clients, err := store.New(db)
	require.NoError(t, err)
	require.NoError(t, clients.Put(context.Background(), domainclient.Client{
		ID:        "c1",
		TokenHash: "hash-laptop",
		Name:      "laptop",
		PairedAt:  at(0),
		LastSeen:  at(0),
	}))
	return clients
}

func TestRevokeStampsRevokedAt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clients := newStoredClients(t)

	require.NoError(t, command.Revoke(ctx, clients, "c1", at(time.Hour)))

	got, err := clients.ByKey(ctx, "c1")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.RevokedAt)
	assert.True(t, got.RevokedAt.Equal(at(time.Hour)))
}

func TestRevokeReportsMissingClient(t *testing.T) {
	t.Parallel()

	clients := newStoredClients(t)
	err := command.Revoke(context.Background(), clients, "missing", at(time.Hour))
	require.ErrorIs(t, err, store.ErrNotFound)
}
