package guard_test

import (
	"testing"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func typing(
	accepted ...string,
) (
	d *mapping.AliasDescriptor,
) {
	d = &mapping.AliasDescriptor{}
	if len(accepted) == 0 {
		return d
	}
	d.Presentation.PromptSubmit = &descriptor.PromptSubmitSpec{
		Type: &mapping.AliasDescriptorPromptTypeSpec{AcceptsDuring: accepted},
	}
	return d
}

func compacting(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMarker, "", "", session.Marker{Kind: session.MarkerCompactionStarted})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func workingInBackground(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	row, err := ledger.NewRow(ledgerrow.KindSubagent, "T-1", "a-1", ledgersubagent.Body{Phase: ledgersubagent.Start})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func handed(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	message, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: requestID, Text: "next", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryType, RunnerID: runnerID,
	})
	require.NoError(t, err)
	joined, err := ledger.NewRow(ledgerrow.KindPromptSettled, "", "", ledgerprompt.Settled{
		RequestID: requestID, Consumed: true, Reason: ledgerprompt.ReasonJoinedTurn,
	})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, message, joined)
	require.NoError(t, err)
}

func atWork(
	_ *testing.T,
	l *memoryLedger,
) {
	l.atWork = true
}

func after(
	t *testing.T,
	prepare ...func(*testing.T, *memoryLedger),
) (
	l *memoryLedger,
	st ledger.State,
) {
	t.Helper()
	l = newLedger()
	for _, step := range prepare {
		step(t, l)
	}
	st, err := l.State(t.Context(), threadID)
	require.NoError(t, err)
	return l, st
}

func TestTakesWhileWorking_OnlyDuringTheMomentsTheProviderAccepts(t *testing.T) {
	tests := []struct {
		name     string
		accepted []string
		prepare  []func(*testing.T, *memoryLedger)
		want     bool
	}{
		{"idle", []string{"turn", "compaction"}, nil, false},
		{"a turn it accepts", []string{"turn"}, []func(*testing.T, *memoryLedger){runningTurn}, true},
		{"a turn it refuses", []string{"compaction"}, []func(*testing.T, *memoryLedger){runningTurn}, false},
		{"a subagent still at work", []string{"turn"}, []func(*testing.T, *memoryLedger){workingInBackground}, true},
		{"a compaction it accepts", []string{"compaction"}, []func(*testing.T, *memoryLedger){compacting}, true},
		{"a compaction it refuses", []string{"turn"}, []func(*testing.T, *memoryLedger){compacting}, false},
		{"both and it refuses one", []string{"turn"}, []func(*testing.T, *memoryLedger){runningTurn, compacting}, false},
		{"at work on what it was handed", []string{"turn"}, []func(*testing.T, *memoryLedger){handed, atWork}, true},
		{"done with what it was handed", []string{"turn"}, []func(*testing.T, *memoryLedger){handed}, false},
		{"at work on nothing it was handed", []string{"turn"}, []func(*testing.T, *memoryLedger){atWork}, false},
		{"a provider nothing is typed into", nil, []func(*testing.T, *memoryLedger){runningTurn}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, st := after(t, tc.prepare...)

			assert.Equal(t, tc.want, newGuard(l).TakesWhileWorking(st, model.Runner{TerminalSession: terminal}, typing(tc.accepted...)))
		})
	}
}
