package legacy

import (
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

func TestTerminals_SessionsLandInTheOwnersStore(t *testing.T) {
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	rows := memory.NewStore(func(s sessionrow.Row) string { return s.ID })
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)
	writer, err := Terminals{Sessions: rows}.Open(t.Context(), h)
	require.NoError(t, err)

	require.NoError(t, writer.PutSession(t.Context(), domainterminal.Record{
		ID: "imported-session", ThreadID: "imported-thread", SpaceID: "imported-space", CWD: "/work", Shell: "/bin/zsh", CreatedAt: created,
	}))

	got, err := rows.FindByKey(t.Context(), "imported-session")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "imported-thread", got.ThreadID)
	assert.Equal(t, "imported-space", got.SpaceID)
	assert.Equal(t, "/work", got.CWD)
	assert.Equal(t, "suspended", got.State)
	assert.True(t, created.Equal(got.CreatedAt))
}
