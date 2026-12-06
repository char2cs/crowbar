package ledger_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func compactionRow(
	t *testing.T,
	kind string,
) ledger.Row {
	t.Helper()
	return mustRow(t, ledger.KindMarker, "", ledger.Marker{Kind: kind})
}

func TestStore_AnOpenCompactionIsEndedAheadOfTheRowThatOutlivesIt(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", compactionRow(t, ledger.MarkerCompactionStarted))
	require.NoError(t, err)

	rows, st, err := s.Append(ctx, "c1", prompt(t, "r1", "a"), started(t, "r1"))
	require.NoError(t, err)

	require.Len(t, rows, 3)
	assert.Equal(t, []int64{2, 3, 4}, seqs(rows))
	assert.Equal(t, ledger.KindMarker, rows[1].Kind)
	assert.Equal(t, ledger.KindTurnStarted, rows[2].Kind)
	open, _ := st.Compaction()
	assert.False(t, open)
}

func TestStore_CompactingChatsListsOnlyAnUnendedCompaction(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "stuck", compactionRow(t, ledger.MarkerCompactionStarted))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "done",
		compactionRow(t, ledger.MarkerCompactionStarted), compactionRow(t, ledger.MarkerCompactionEnded))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "never", prompt(t, "r1", `"kind":"compaction_started"`))
	require.NoError(t, err)

	chats, err := s.CompactingChats(ctx)

	require.NoError(t, err)
	assert.Equal(t, []string{"stuck"}, chats)
}
