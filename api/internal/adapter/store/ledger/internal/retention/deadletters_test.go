package retention_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/retention"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
)

func TestStore_DeadLettersKeepThePayloadTruncatedAt64KiB(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	payload := make([]byte, 70000)

	require.NoError(t, s.DeadLetter(t.Context(), ledgerstore.DeadLetter{
		RunnerID: "r1", Provider: "p", Event: "tool_pre", Reason: "unknown_runner", Payload: payload,
	}))

	var stored struct {
		Length    int
		Truncated bool
		ChatID    string
	}
	require.NoError(t, db.Raw(`SELECT length(payload) AS length, truncated, chat_id FROM ledger_dead_letters`).
		Scan(&stored).Error)
	assert.Equal(t, 65536, stored.Length)
	assert.True(t, stored.Truncated)
	assert.Empty(t, stored.ChatID, "a runner Crowbar does not know names no chat")
}

func TestStore_DeadLettersAreCountedByReasonAndForgottenWithTheirChat(t *testing.T) {
	s, err := ledgerstore.Open(t.Context(), openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName)), clock)
	require.NoError(t, err)
	for _, d := range []ledgerstore.DeadLetter{{ChatID: "c1", Reason: "a"}, {ChatID: "c1", Reason: "b"}, {ChatID: "c2", Reason: "a"}} {
		require.NoError(t, s.DeadLetter(t.Context(), d))
	}

	require.NoError(t, s.Forget(t.Context(), "c1"))

	count, err := s.DeadLetterCount(t.Context(), "a", "b")
	require.NoError(t, err)
	assert.Equal(t, 1, count, "c2's alone are left")
	count, err = s.DeadLetterCount(t.Context(), "b")
	require.NoError(t, err)
	assert.Zero(t, count)
}

func TestStore_DeadLettersOlderThanTheRetentionArePurgedAtOpen(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	now := fixedNow()
	at := func() time.Time { return now }
	s, err := ledgerstore.Open(t.Context(), db, at)
	require.NoError(t, err)
	for _, d := range []ledgerstore.DeadLetter{
		{Reason: "unknown_runner"}, {ChatID: "c1", Reason: "foreign_conversation"},
	} {
		require.NoError(t, s.DeadLetter(t.Context(), d))
	}
	now = now.Add(retention.MaxAge / 2)
	require.NoError(t, s.DeadLetter(t.Context(), ledgerstore.DeadLetter{Reason: "unknown_runner"}))

	now = fixedNow().Add(retention.MaxAge + time.Second)
	s, err = ledgerstore.Open(t.Context(), db, at)
	require.NoError(t, err)

	count, err := s.DeadLetterCount(t.Context(), "unknown_runner", "foreign_conversation")
	require.NoError(t, err)
	assert.Equal(t, 1, count, "only the letter younger than the retention is kept")
}

func TestStore_AFailedDeadLetterPurgeStillOpens(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	require.NoError(t, s.DeadLetter(t.Context(), ledgerstore.DeadLetter{Reason: "unknown_runner"}))
	require.NoError(t, db.Exec(`CREATE TRIGGER keep_letters BEFORE DELETE ON ledger_dead_letters
		BEGIN SELECT RAISE(ABORT, 'kept'); END`).Error)
	later := func() time.Time { return fixedNow().Add(retention.MaxAge + time.Second) }

	s, err = ledgerstore.Open(t.Context(), db, later)

	require.NoError(t, err)
	count, err := s.DeadLetterCount(t.Context(), "unknown_runner")
	require.NoError(t, err)
	assert.Equal(t, 1, count, "the purge did not run, and nothing else was lost")
}

func TestStore_DeadLetterCountReadsAnIndex(t *testing.T) {
	db := openDB(t, ":memory:")
	_, err := ledgerstore.Open(t.Context(), db, time.Now)
	require.NoError(t, err)

	var plan []struct{ Detail string }
	require.NoError(t, db.Raw("EXPLAIN QUERY PLAN "+retention.CountSQL, []string{"a", "b"}).Scan(&plan).Error)

	require.NotEmpty(t, plan)
	assert.Contains(t, fmt.Sprint(plan), "COVERING INDEX")
}

func fixedNow() time.Time {
	return time.Date(2026, 10, 18, 9, 30, 0, 123456000, time.UTC)
}

func clock() time.Time { return fixedNow() }

func openDB(
	t *testing.T,
	path string,
) *gorm.DB {
	t.Helper()
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() { closeDB(t, db) })
	return db
}

func closeDB(
	t *testing.T,
	db *gorm.DB,
) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
}
