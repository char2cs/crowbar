package crash_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	brokenAt         = "not-a-time"
	healthyAt        = "2026-01-01T00:00:00Z"
	laterHealthyAt   = "2026-01-01T00:00:01Z"
	otherChatAt      = "2026-01-01T00:00:02Z"
	chatWithRows     = "c1"
	otherChat        = "c2"
	chatWithoutRows  = "ghost"
	firstRowKey      = "c1/1"
	ledgerSeedFormat = `INSERT INTO chat_ledger VALUES ('%s', 1, '%s'), ('%s', 2, '%s'), ('%s', 1, '%s')`
)

func seedLedger(
	t *testing.T,
	root string,
) (
	path string,
) {
	t.Helper()
	path = crash.LedgerPath(root)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TABLE chat_ledger (chat_id TEXT, seq INTEGER, at TEXT)`).Error)
	require.NoError(t, db.Exec(fmt.Sprintf(ledgerSeedFormat, chatWithRows, healthyAt, chatWithRows, laterHealthyAt, otherChat, otherChatAt)).Error)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	return path
}

func ledgerTimes(
	t *testing.T,
	path string,
) (
	times map[string]string,
) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)
	var rows []struct {
		ChatID string
		Seq    int
		At     string
	}
	require.NoError(t, db.Raw(`SELECT chat_id, seq, at FROM chat_ledger`).Scan(&rows).Error)
	times = map[string]string{}
	for _, row := range rows {
		times[fmt.Sprintf("%s/%d", row.ChatID, row.Seq)] = row.At
	}
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	return times
}

func requireOnlyBroken(
	t *testing.T,
	times map[string]string,
	wantBroken string,
) {
	t.Helper()
	for key, at := range times {
		require.Equal(t, key == wantBroken, at == brokenAt, key)
	}
}

func TestCorruptLedgerInject(t *testing.T) {
	tests := []struct {
		name        string
		chat        string
		wantErr     error
		wantJournal []string
		wantBroken  string
	}{
		{name: "the first row of the chat breaks", chat: chatWithRows, wantJournal: []string{"healthy", "stop", "healthy"}, wantBroken: firstRowKey},
		{name: "a chat without rows", chat: chatWithoutRows, wantErr: crash.ErrNoLedgerRow, wantJournal: []string{"healthy", "stop"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := seedLedger(t, root)
			journal := []string{}
			start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{{Pid: 1, Journal: &journal}, {Pid: 2, Journal: &journal}}}
			host := boot.NewHost(engine.Spec{}, start.Start)
			require.NoError(t, host.Boot(context.Background()))

			err := crash.NewCorruptLedger(host, root).Inject(context.Background(), tc.chat)

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantJournal, journal)
			requireOnlyBroken(t, ledgerTimes(t, path), tc.wantBroken)
		})
	}
}
