package migration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestOpenDataTranscripts_WithoutALedgerRewritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	noStore, err := openDataTranscripts(h)
	require.NoError(t, err)
	testutil.WriteFile(t, h, "state/store/agents.db", "")
	noTable, err := openDataTranscripts(h)
	require.NoError(t, err)

	for name, transcripts := range map[string]dataTranscripts{"no store": noStore, "no table": noTable} {
		rewritten, err := transcripts.rewrite(context.Background(), "c1")

		require.NoError(t, err, name)
		assert.Zero(t, rewritten, name)
		require.NoError(t, transcripts.close(), name)
	}
}
