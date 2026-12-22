package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestLedgerHeadsPointAtTheirLastRow(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	ledger := probe.StateFile(home, "store", "chat_ledger.db")
	require.Equal(t, 0, probe.Count(t, ledger,
		"SELECT COUNT(*) FROM chat_ledger_heads AS head WHERE head.last_seq <> (SELECT MAX(seq) FROM chat_ledger WHERE chat_id = head.chat_id)"))
	require.Equal(t, 0, probe.Count(t, ledger, "SELECT COUNT(*) FROM ledger_dead_letters"))
}

func TestLedgerRowsAreOrderedWithinTheirChat(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	ledger := probe.StateFile(home, "store", "chat_ledger.db")
	require.Equal(t, 0, probe.Count(t, ledger,
		"SELECT COUNT(*) FROM chat_ledger AS row WHERE row.seq > 1 AND NOT EXISTS (SELECT 1 FROM chat_ledger WHERE chat_id = row.chat_id AND seq = row.seq - 1 AND at < row.at)"))
}
