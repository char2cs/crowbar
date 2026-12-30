package relay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

func TestNewLedgerWatch_LooksOnlyAtWhatCanMoveAChat(t *testing.T) {
	tests := []struct {
		name  string
		kinds []ledger.Kind
		want  int
	}{
		{name: "a turn that ended", kinds: []ledger.Kind{ledger.KindTurnEnded}, want: 1},
		{name: "a runner that started", kinds: []ledger.Kind{ledger.KindRunnerStarted}},
		{name: "a tool call", kinds: []ledger.Kind{ledger.KindToolCall}},
		{name: "a command among chunks", kinds: []ledger.Kind{ledger.KindToolCall, ledger.KindShell}, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, looks(tc.kinds))
		})
	}
}

func looks(
	kinds []ledger.Kind,
) (looked int) {
	rows := make([]ledger.Row, len(kinds))
	for i, kind := range kinds {
		rows[i] = ledger.Row{Kind: kind}
	}
	relay.NewLedgerWatch(func(string) { looked++ })("t1", rows, ledger.State{})
	return looked
}
