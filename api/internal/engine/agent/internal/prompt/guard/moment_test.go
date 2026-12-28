package guard_test

import (
	"testing"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"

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

func stateAfter(
	t *testing.T,
	prepare ...func(*testing.T, *memoryLedger),
) ledger.State {
	t.Helper()
	l := newLedger()
	for _, step := range prepare {
		step(t, l)
	}
	st, err := l.State(t.Context(), threadID)
	require.NoError(t, err)
	return st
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
		{"a provider nothing is typed into", nil, []func(*testing.T, *memoryLedger){runningTurn}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := stateAfter(t, tc.prepare...)

			assert.Equal(t, tc.want, guard.TakesWhileWorking(st, typing(tc.accepted...)))
		})
	}
}
