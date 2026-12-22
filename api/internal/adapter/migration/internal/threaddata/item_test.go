package threaddata_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threaddata"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadDataImpl_ARerunAfterACrashMovesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	db := openAgents(t, h)
	require.NoError(t, db.Exec("INSERT INTO chat_ledger VALUES ('c1', 1, ?)", `{"text":"chats/c1/attachments/a1.png"}`).Error)

	err := runThreadData(t, h, crashingAfter(threaddata.Impl()))
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errCrashed.Error())
	testutil.WriteFile(t, h, "chats/c1/relay/r1.json", "left behind")

	require.NoError(t, runThreadData(t, h, threaddata.Impl()))

	got, err := os.ReadFile(filepath.Join(h.Root(), "threads/c1/relay/r1.json"))
	require.NoError(t, err)
	assert.Equal(t, "relay", string(got))
	assert.NoDirExists(t, filepath.Join(h.Root(), "chats/c1/relay"), "the original of a checkpointed thread goes")
	assert.JSONEq(t, `{"text":"threads/c1/attachments/a1.png"}`, ledgerBody(t, db, "c1"))
	assert.Equal(t, migratetally.Counts{"moved_files": 5, "rewritten_refs": 1}, lastCounts(t, h))
}
