package data_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/data"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadDataImpl_ALedgerStoreWithoutTheTableRewritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	testutil.WriteFile(t, h, "state/store/agents.db", "")

	require.NoError(t, runThreadData(t, h, data.Impl()))

	assert.Equal(t, migratetally.Counts{"moved_files": 5, "rewritten_refs": 0}, lastCounts(t, h))
}
