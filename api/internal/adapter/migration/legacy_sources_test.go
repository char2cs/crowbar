package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestNewLegacySources_ReadsNothingFromAnEmptyHome(t *testing.T) {
	h := testutil.FixtureHome(t)
	sources := migration.NewLegacySources()

	read, err := sources.Snapshots.Snapshot(t.Context(), h)
	require.NoError(t, err)
	chats, err := sources.Chats.Chats(t.Context(), h)
	require.NoError(t, err)
	operations, err := sources.Operations.Operations(t.Context(), h)
	require.NoError(t, err)
	rows, err := sources.Ledger(h).Rows(t.Context(), "none")
	require.NoError(t, err)

	assert.Empty(t, read.Rows)
	assert.Empty(t, chats)
	assert.Empty(t, operations)
	assert.Empty(t, rows)
}
