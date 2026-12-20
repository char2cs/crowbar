package internal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func checkMigrateTerminals_SessionsLandInTheOwnersStore(
	t *testing.T,
	in builtStack,
) {
	args, err := importArgs(t.Context(), testEnv(t), in.Layers)
	require.NoError(t, err)
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)
	writer, err := args.Terminals.Open(t.Context(), in.Adapters.Home())
	require.NoError(t, err)

	require.NoError(t, writer.PutSession(t.Context(), migration.TerminalRecord{
		ID: "imported-session", ThreadID: "imported-thread", SpaceID: "imported-space", CWD: "/work", Shell: "/bin/zsh", CreatedAt: created,
	}))

	rows, err := openRows[terminal.StoreSession](in.Adapters.Store(adapter.Terminal))
	require.NoError(t, err)
	got, err := rows.FindByKey(t.Context(), "imported-session")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "imported-thread", got.ThreadID)
	assert.Equal(t, "imported-space", got.SpaceID)
	assert.Equal(t, "/work", got.CWD)
	assert.Equal(t, "suspended", got.State)
	assert.True(t, created.Equal(got.CreatedAt))
}
