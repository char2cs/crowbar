package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func moveRow(
	t *testing.T,
	branch string,
	base string,
	to string,
) (
	row ledger.Row,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", ledger.Move{
		Phase: ledger.MoveRequested, RequestID: "req", BranchOut: to == "", Branch: branch, Base: base, To: to,
	})
	require.NoError(t, err)
	row.ChatID = "c1"
	row.Seq = 1
	return row
}

func TestHandoffImpl_CarriesPendingBranchOuts(t *testing.T) {
	local := []domain.Workspace{{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a"}}
	tests := map[string]struct {
		chats   []migration.LegacyChat
		ledgers handoffLedger
		want    map[string]string
		counts  migrate.Counts
	}{
		"a pending branch-out is keyed by the source folder": {
			chats:   []migration.LegacyChat{{ID: "c1", Workspace: "w1"}},
			ledgers: handoffLedger{"c1": {moveRow(t, "feat-x", "abc123", "")}},
			want:    map[string]string{"move/repo:/repo/wt:/wt/a/c1": `{"threadId":"c1","branch":"feat-x","base":"abc123"}`},
			counts:  migrate.Counts{"pending-moves": 1},
		},
		"a plain pending move is not handed": {
			chats:   []migration.LegacyChat{{ID: "c1", Workspace: "w1"}},
			ledgers: handoffLedger{"c1": {moveRow(t, "", "", "folder-2")}},
			want:    map[string]string{},
			counts:  migrate.Counts{},
		},
		"a chat with an empty ledger hands nothing": {
			chats:   []migration.LegacyChat{{ID: "c1", Workspace: "w1"}},
			ledgers: handoffLedger{},
			want:    map[string]string{},
			counts:  migrate.Counts{},
		},
		"a chat outside every workspace hands nothing": {
			chats:   []migration.LegacyChat{{ID: "c1", Workspace: "gone"}},
			ledgers: handoffLedger{"c1": {moveRow(t, "feat-x", "abc123", "")}},
			want:    map[string]string{},
			counts:  migrate.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := runHandoff(t, handoffCase{workspaces: local, chats: tc.chats, ledgers: tc.ledgers})

			requireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
