package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
)

func TestTouchMovesLastSeen(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clients := newStoredClients(t)

	require.NoError(t, command.Touch(ctx, clients, "c1", at(time.Hour)))

	got, err := clients.ByKey(ctx, "c1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.True(t, got.LastSeen.Equal(at(time.Hour)))
}

func TestTouchReportsMissingClient(t *testing.T) {
	t.Parallel()

	clients := newStoredClients(t)
	err := command.Touch(context.Background(), clients, "missing", at(time.Hour))
	require.ErrorIs(t, err, store.ErrNotFound)
}
