package handoffscan_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestHandoffImpl_CarriesPendingBranchOuts(t *testing.T) {
	local := []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a"}}
	tests := map[string]struct {
		chats   []chat.Chat
		ledgers handofffix.LedgerFake
		want    map[string]string
		counts  migratetally.Counts
	}{
		"a pending branch-out is keyed by the source folder": {
			chats:   []chat.Chat{{ID: "c1", Workspace: "w1"}},
			ledgers: handofffix.LedgerFake{"c1": {handoffscanfix.MoveRow(t, "feat-x", "abc123", "")}},
			want:    map[string]string{"move/repo:/repo/wt:/wt/a/c1": `{"threadId":"c1","branch":"feat-x","base":"abc123"}`},
			counts:  migratetally.Counts{"pending-moves": 1},
		},
		"a plain pending move is not handed": {
			chats:   []chat.Chat{{ID: "c1", Workspace: "w1"}},
			ledgers: handofffix.LedgerFake{"c1": {handoffscanfix.MoveRow(t, "", "", "folder-2")}},
			want:    map[string]string{},
			counts:  migratetally.Counts{},
		},
		"an applying branch-out is carried": {
			chats:   []chat.Chat{{ID: "c1", Workspace: "w1"}},
			ledgers: handofffix.LedgerFake{"c1": {handoffscanfix.LegacyMoveRow(t, 1, "req", ledgermove.Applying, "feat-x", "abc123", "")}},
			want:    map[string]string{"move/repo:/repo/wt:/wt/a/c1": `{"threadId":"c1","branch":"feat-x","base":"abc123"}`},
			counts:  migratetally.Counts{"pending-moves": 1},
		},
		"a settled branch-out is not handed": {
			chats: []chat.Chat{{ID: "c1", Workspace: "w1"}},
			ledgers: handofffix.LedgerFake{"c1": {
				handoffscanfix.MoveRow(t, "feat-x", "abc123", ""),
				handoffscanfix.LegacyMoveRow(t, 2, "req", ledgermove.Done, "feat-x", "abc123", "folder-2"),
			}},
			want:   map[string]string{},
			counts: migratetally.Counts{},
		},
		"a chat with an empty ledger hands nothing": {
			chats:   []chat.Chat{{ID: "c1", Workspace: "w1"}},
			ledgers: handofffix.LedgerFake{},
			want:    map[string]string{},
			counts:  migratetally.Counts{},
		},
		"a chat outside every workspace hands nothing": {
			chats:   []chat.Chat{{ID: "c1", Workspace: "gone"}},
			ledgers: handofffix.LedgerFake{"c1": {handoffscanfix.MoveRow(t, "feat-x", "abc123", "")}},
			want:    map[string]string{},
			counts:  migratetally.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := handofffix.RunHandoff(t, handofffix.HandoffCase{Workspaces: local, Chats: tc.chats, Ledgers: tc.ledgers})

			handofffix.RequireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
