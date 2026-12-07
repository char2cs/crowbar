package migration

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSource_ReadsOneChatAtATimeOldestFirst(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeLegacy(t, h, chatA(), chatB())
	all, err := readLegacy(context.Background(), h)
	require.NoError(t, err)
	src, err := openSource(context.Background(), h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, src.Close()) })

	ids, err := src.ids(context.Background())
	require.NoError(t, err)
	b, err := src.load(context.Background(), "chat-b")
	require.NoError(t, err)

	assert.Equal(t, []string{"chat-b", "chat-a"}, ids, "chat-b's records are older")
	assert.Equal(t, all[1], b)
	for _, turn := range b.Turns {
		assert.Equal(t, "chat-b", turn.ChatID)
	}
}

func TestSource_ARowKeyedOtherwiseIsStillReadWithItsChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeLegacy(t, h, chatA(), chatB())
	want, err := readLegacy(context.Background(), h)
	require.NoError(t, err)
	conn := writable(t, filepath.Join(h.Store(), ActivityDB))
	_, err = conn.ExecContext(t.Context(), "UPDATE agent_turns SET key = 'stray-' || id WHERE rowid = "+
		"(SELECT min(rowid) FROM agent_turns WHERE chat_id = 'chat-a')")
	require.NoError(t, err)
	require.NoError(t, conn.Close())

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}
