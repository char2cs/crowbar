package read_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/read"
	fixturepkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLiveRunners_ListsTheRunnersStillOnAChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	db := fixture.Writable(t, filepath.Join(fixturepkg.StoreDir(t, h), legacydb.RunnerDB), legacydb.RunnersDDL)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for _, r := range []struct {
		id, chat, provider string
		started            time.Time
	}{
		{"r-later", "c2", "codex", at.Add(time.Minute)},
		{"r-first", "c1", "claude", at},
		{"r-parked", "", "claude", at},
		{"r-unnamed", "c3", "", at},
		{"r-undated", "c4", "claude", time.Time{}},
	} {
		_, err := db.ExecContext(t.Context(),
			"INSERT INTO agent_runners (id, current_chat_id, provider_id, started_at) VALUES (?, ?, ?, ?)",
			r.id, r.chat, r.provider, r.started)
		require.NoError(t, err)
	}
	_, err := db.ExecContext(t.Context(), "UPDATE agent_runners SET started_at = 'garbled' WHERE id = 'r-undated'")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	got, err := read.LiveRunners(context.Background(), h)

	require.NoError(t, err)
	assert.Equal(t, []dialogue.Runner{
		{ID: "r-first", ChatID: "c1", ProviderID: "claude", StartedAt: at},
		{ID: "r-later", ChatID: "c2", ProviderID: "codex", StartedAt: at.Add(time.Minute)},
		{ID: "r-undated", ChatID: "c4", ProviderID: "claude"},
	}, got, "a runner on no chat, or of no provider, has nothing to end; an unreadable start is none")
}

func TestLiveRunners_AMissingStoreIsNone(t *testing.T) {
	h := testutil.FixtureHome(t)

	got, err := read.LiveRunners(context.Background(), h)

	require.NoError(t, err)
	assert.Empty(t, got)
	assert.NoDirExists(t, h.Store(), "reading created nothing")
}
