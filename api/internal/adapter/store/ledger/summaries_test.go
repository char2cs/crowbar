package ledger_test

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestSummaries_SayOfEachChatWhatItsWholeHistorySays(t *testing.T) {
	s := newStore(t)
	chats := histories(t)
	for id, rows := range chats {
		require.NoError(t, s.Import(t.Context(), id, numbered(id, fixedNow(), rows...)))
	}

	got, err := s.Summaries(t.Context(), slices.Collect(maps.Keys(chats)))

	require.NoError(t, err)
	assert.False(t, s.HoldsState("idle"), "listing idle chats never folds their history")
	assert.True(t, s.HoldsState("running"), "a chat at work is read whole")
	want := map[string]ledger.Summary{}
	for id := range chats {
		whole, err := s.State(t.Context(), id)
		require.NoError(t, err)
		want[id] = whole.Summary()
	}
	assert.Equal(t, want, got)
}

func TestSummaries_AChatWithoutAHeadIsReadWhole(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	rows := slices.Concat(exchange(t, "r1", "first"), exchange(t, "r2", "second"))
	require.NoError(t, s.Import(t.Context(), "c1", numbered("c1", fixedNow(), rows...)))
	require.NoError(t, db.Exec(`DELETE FROM chat_ledger_heads`).Error)

	got, err := s.Summaries(t.Context(), []string{"c1"})

	require.NoError(t, err)
	assert.Equal(t, "second", got["c1"].Reply)
	assert.True(t, s.HoldsState("c1"))
}
