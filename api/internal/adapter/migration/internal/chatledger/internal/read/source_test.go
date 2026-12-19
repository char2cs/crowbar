package read_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/read"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSource_ReadsOneChatAtATimeOldestFirst(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	all, err := readLegacy(context.Background(), h)
	require.NoError(t, err)
	src, err := read.OpenSource(context.Background(), h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, src.Close()) })

	ids, err := src.Ids(context.Background())
	require.NoError(t, err)
	b, err := src.Load(context.Background(), "chat-b")
	require.NoError(t, err)

	assert.Equal(t, []string{"chat-b", "chat-a"}, ids, "chat-b's records are older")
	assert.Equal(t, all[1], b)
	for _, turn := range b.Turns {
		assert.Equal(t, "chat-b", turn.ChatID)
	}
}

func TestSource_ARowKeyedOtherwiseIsStillReadWithItsChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	want, err := readLegacy(context.Background(), h)
	require.NoError(t, err)
	conn := fixture.Writable(t, filepath.Join(h.Store(), legacydb.ActivityDB))
	_, err = conn.ExecContext(t.Context(), "UPDATE agent_turns SET key = 'stray-' || id WHERE rowid = "+
		"(SELECT min(rowid) FROM agent_turns WHERE chat_id = 'chat-a')")
	require.NoError(t, err)
	require.NoError(t, conn.Close())

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}
