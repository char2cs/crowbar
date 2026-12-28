package guard_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
	runnerID  = "r1"
	terminal  = "pty-1"
)

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
	atWork bool
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]ledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

func (l *memoryLedger) settleCommands(
	ctx context.Context,
	id string,
) {
	_, _, _ = l.Do(ctx, id, func(st ledger.State) (
		[]ledger.Row,
		error,
	) {
		return prompt.SettleConsumed(st, func(p prompt.Prompt) bool { return p.Text == "/context" }, prompt.ReasonProviderBuiltin)
	})
}

func newGuard(
	l *memoryLedger,
	accepted ...string,
) guard.Guard {
	runner := model.Runner{ID: runnerID, TerminalSession: terminal}
	return guard.New(guard.Deps{
		Ledger: l,
		ByThread: func(id string) (
			model.Runner,
			bool,
		) {
			return runner, id == threadID
		},
		ByRunner: func(id string) (
			model.Runner,
			bool,
		) {
			return runner, id == runnerID
		},
		Orphaned: l.State,
		AtWork: func(
			*mapping.AliasDescriptor,
			string,
		) bool {
			return l.atWork
		},
		Commands: l.settleCommands,
		Target: func(
			context.Context,
			string,
			string,
		) (
			submission.Target[*mapping.AliasDescriptor],
			error,
		) {
			return submission.Target[*mapping.AliasDescriptor]{Descriptor: typing(accepted...)}, nil
		},
		Prior: func(
			st ledger.State,
			request,
			text string,
		) (
			prompt.Prompt,
			bool,
			error,
		) {
			found, ok := st.Receipt(request)
			if !ok {
				return prompt.Prompt{}, false, nil
			}
			if found.Text != text {
				return prompt.Prompt{}, false, submission.ErrRequestIDConflict
			}
			return found, true, nil
		},
	})
}

func runningTurn(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", session.TurnStarted{RunnerID: runnerID, Provider: "claude"})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func pendingReceipt(
	t *testing.T,
	l *memoryLedger,
	runner string,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: requestID, Text: "hello", Origin: prompt.OriginCrowbar,
		Delivery: prompt.DeliveryRestart, RunnerID: runner,
	})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestGuardRequireNotBusy(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *memoryLedger)
		wantErr error
	}{
		{"idle thread", func(
			*testing.T,
			*memoryLedger,
		) {
		}, nil},
		{"running turn", runningTurn, submission.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.prepare(t, l)

			err := newGuard(l).RequireNotBusy(t.Context(), threadID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireNoPending(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *memoryLedger)
		wantErr error
	}{
		{"nothing pending", func(
			*testing.T,
			*memoryLedger,
		) {
		}, nil},
		{"a live runner's prompt pending", func(
			t *testing.T,
			l *memoryLedger,
		) {
			t.Helper()
			pendingReceipt(t, l, runnerID)
		}, submission.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.prepare(t, l)

			err := newGuard(l).RequireNoPending(t.Context(), threadID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireAcceptingNeedsAnIdleThreadWithNothingPending(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *memoryLedger)
		wantErr error
	}{
		{"idle", func(
			*testing.T,
			*memoryLedger,
		) {
		}, nil},
		{"busy", runningTurn, submission.ErrBusy},
		{"compacting", compacting, nil},
		{"pending", func(
			t *testing.T,
			l *memoryLedger,
		) {
			t.Helper()
			pendingReceipt(t, l, runnerID)
		}, submission.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.prepare(t, l)

			err := newGuard(l).RequireAccepting(t.Context(), threadID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireNotBusy_AnIdleCLIHasRunTheCommandsItWasGiven(t *testing.T) {
	l := newLedger()
	row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: requestID, Text: "/context", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryType, RunnerID: runnerID,
	})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)

	require.NoError(t, newGuard(l).RequireNotBusy(t.Context(), threadID))
	require.NoError(t, newGuard(l).RequireNoPending(t.Context(), threadID))
}

func TestGuardRequireNotBusy_ACLIAtWorkOnWhatItWasHandedIsBusy(t *testing.T) {
	l := newLedger()
	handed(t, l)

	require.NoError(t, newGuard(l).RequireNotBusy(t.Context(), threadID))
	l.atWork = true
	require.ErrorIs(t, newGuard(l).RequireNotBusy(t.Context(), threadID), submission.ErrBusy)
	require.NoError(t, newGuard(l, "turn").RequireAccepting(t.Context(), threadID))
}

func untouched(
	*testing.T,
	*memoryLedger,
) {
}

func TestGuardRequireIdle(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		runner  string
		prepare func(*testing.T, *memoryLedger)
		wantErr error
	}{
		{"unknown thread", "nope", runnerID, untouched, submission.ErrSessionUnavailable},
		{"another runner holds it", threadID, "other", untouched, submission.ErrBusy},
		{"the runner is mid turn", threadID, runnerID, runningTurn, submission.ErrBusy},
		{"the runner is idle", threadID, runnerID, untouched, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.prepare(t, l)

			err := newGuard(l).RequireIdle(t.Context(), tc.thread, tc.runner)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireAccepting_AProviderThatTakesMessagesWhileItWorksAcceptsOne(t *testing.T) {
	l := newLedger()
	runningTurn(t, l)

	require.NoError(t, newGuard(l, "turn").RequireAccepting(t.Context(), threadID))
	require.ErrorIs(t, newGuard(l, "compaction").RequireAccepting(t.Context(), threadID), submission.ErrBusy)
}
