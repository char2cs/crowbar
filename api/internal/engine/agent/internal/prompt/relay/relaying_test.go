package relay_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
	runnerID  = "r1"
)

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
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

type pushes struct {
	ledger    *memoryLedger
	connected bool
	restart   bool
	pushErr   error
	pushed    []map[string]string
	recorded  []ledger.Entry
	failed    []error
	lost      int
	injected  []string
	note      string
}

func (p *pushes) sender() relay.Sender {
	return relay.NewSender(relay.Deps{
		Ledger:    p.ledger,
		Connected: func(string) bool { return p.connected },
		Push: func(
			_ context.Context,
			_ string,
			values map[string]string,
		) error {
			p.pushed = append(p.pushed, values)
			return p.pushErr
		},
		LoseAPISession: func(
			context.Context,
			string,
			model.Runner,
			string,
			error,
		) {
			p.lost++
		},
		RecordInjection: func(
			_ string,
			docs ...string,
		) {
			p.injected = append(p.injected, docs...)
		},
		Selection: func(
			context.Context,
			string,
			model.Runner,
			*mapping.AliasDescriptor,
		) (
			bool,
			error,
		) {
			return p.restart, nil
		},
		Dispatch: func(
			_,
			text string,
		) (
			string,
			error,
		) {
			return text, nil
		},
		Record: func(
			_ context.Context,
			entry ledger.Entry,
		) (
			string,
			error,
		) {
			p.recorded = append(p.recorded, entry)
			return p.note, nil
		},
		Fail: func(
			_ context.Context,
			_,
			_ string,
			cause error,
		) error {
			p.failed = append(p.failed, cause)
			return cause
		},
		Commit: func(
			_ context.Context,
			_,
			_,
			carrier string,
		) (
			submission.Submission,
			error,
		) {
			return submission.Submission{RunnerID: carrier}, nil
		},
	})
}

func newPushes() *pushes {
	return &pushes{ledger: newLedger(), connected: true}
}

func (p *pushes) send(
	t *testing.T,
) (
	submission.Submission,
	bool,
	error,
) {
	t.Helper()
	return p.sender().Send(t.Context(), submission.Request[*mapping.AliasDescriptor]{
		ID: requestID, Text: "hello", Lead: "a thread is meant", Record: record.Record{ID: threadID},
		Live:   model.Runner{ID: runnerID, ProviderID: "codex"},
		Target: submission.Target[*mapping.AliasDescriptor]{Descriptor: &mapping.AliasDescriptor{ID: "codex"}, Cwd: "/work"},
	})
}

func (p *pushes) bind(
	t *testing.T,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindSessionBound, "", "", session.Bound{
		Provider: "codex", SessionID: "s-9", Cause: runner.CauseAssigned,
	})
	require.NoError(t, err)
	_, _, err = p.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestSenderSend_PushesOverAnOpenAPIConnection(t *testing.T) {
	p := newPushes()

	got, handled, err := p.send(t)

	require.NoError(t, err)
	assert.True(t, handled)
	assert.Equal(t, []map[string]string{{"session_id": "", "cwd": "/work", "text": "hello"}}, p.pushed)
	assert.Equal(t, runnerID, got.RunnerID)
	require.Len(t, p.recorded, 1)
	assert.Equal(t, prompt.DeliveryAPI, p.recorded[0].Delivery)
	assert.Equal(t, "a thread is meant", p.recorded[0].Lead)
}

func TestSenderSend_PushesTheBoundSession(t *testing.T) {
	p := newPushes()
	p.bind(t)

	_, _, err := p.send(t)

	require.NoError(t, err)
	require.Len(t, p.pushed, 1)
	assert.Equal(t, "s-9", p.pushed[0]["session_id"])
}

func TestSenderSend_PrependsTheMoveNoteAndRecordsItAsInjected(t *testing.T) {
	p := newPushes()
	p.note = "moved to f2\n"

	_, _, err := p.send(t)

	require.NoError(t, err)
	assert.Equal(t, "moved to f2\nhello", p.pushed[0]["text"])
	assert.Equal(t, []string{"moved to f2"}, p.injected)
}

func TestSenderSend_LeavesAThreadWithoutAnAPIConnectionToTheOtherDeliveries(t *testing.T) {
	p := newPushes()
	p.connected = false

	_, handled, err := p.send(t)

	require.NoError(t, err)
	assert.False(t, handled)
	assert.Empty(t, p.pushed)
}

func TestSenderSend_RestartsInsteadOfPushingWhenTheSelectionNeedsARestart(t *testing.T) {
	p := newPushes()
	p.restart = true

	_, handled, err := p.send(t)

	require.NoError(t, err)
	assert.False(t, handled)
	assert.Empty(t, p.pushed)
	assert.Empty(t, p.recorded)
}

func TestSenderSend_PushFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
		lost int
	}{
		{"a lost session", protocol.ErrApidriverSessionLost, submission.ErrSessionLost, 1},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newPushes()
			p.pushErr = tc.err

			_, handled, err := p.send(t)

			assert.True(t, handled)
			require.ErrorIs(t, err, tc.want)
			require.Len(t, p.failed, 1)
			assert.Equal(t, tc.lost, p.lost)
		})
	}
}
