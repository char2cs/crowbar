package entry_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/seal"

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

func pendingMessage() prompt.UserMessage {
	return prompt.UserMessage{
		RequestID: requestID, Text: "hello", Origin: prompt.OriginCrowbar,
		Delivery: prompt.DeliveryType, RunnerID: runnerID,
	}
}

func appendMessage(
	t *testing.T,
	l *memoryLedger,
	message prompt.UserMessage,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", message)
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func state(
	t *testing.T,
	l *memoryLedger,
) ledger.State {
	t.Helper()
	st, err := l.State(t.Context(), threadID)
	require.NoError(t, err)
	return st
}

func addressed(
	e ledger.Entry,
) ledger.Entry {
	e.ThreadID = threadID
	if e.RequestID == "" {
		e.RequestID = requestID
	}
	return e
}

func TestRecorderRecord_RecordsAPendingPrompt(t *testing.T) {
	tests := []struct {
		name         string
		entry        ledger.Entry
		wantDispatch string
	}{
		{"dispatch equal to the text is dropped", ledger.Entry{Text: "hi", Dispatch: "hi"}, ""},
		{"a distinct dispatch is kept", ledger.Entry{Text: "hi", Dispatch: "/hi"}, "/hi"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.entry.ThreadID, tc.entry.RequestID = threadID, requestID
			tc.entry.Delivery, tc.entry.Carrier = prompt.DeliveryType, runnerID

			_, err := entry.NewRecorder(l, seal.NewBook()).Record(t.Context(), tc.entry)

			require.NoError(t, err)
			got, ok := state(t, l).Receipt(requestID)
			require.True(t, ok)
			assert.Equal(t, prompt.StatusPending, got.Status)
			assert.Equal(t, tc.entry.Text, got.Text)
			assert.Equal(t, tc.wantDispatch, got.Dispatch)
			assert.Equal(t, runnerID, got.RunnerID)
		})
	}
}

func TestRecorderRecord_Refusals(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		prepare func(*testing.T, *memoryLedger)
		entry   ledger.Entry
		wantErr error
	}{
		{
			"admit hook refuses",
			func(
				*testing.T,
				*memoryLedger,
			) {
			},
			ledger.Entry{Delivery: prompt.DeliveryType, Admit: func(ledger.State) error { return boom }},
			boom,
		},
		{
			"same request id again",
			func(
				t *testing.T,
				l *memoryLedger,
			) {
				t.Helper()
				appendMessage(t, l, pendingMessage())
			},
			ledger.Entry{Delivery: prompt.DeliveryType, Text: "hello"},
			submission.ErrRequestIDConflict,
		},
		{
			"restart delivery while another prompt is pending",
			func(
				t *testing.T,
				l *memoryLedger,
			) {
				t.Helper()
				appendMessage(t, l, pendingMessage())
			},
			ledger.Entry{Delivery: prompt.DeliveryRestart, RequestID: "other", Text: "next"},
			submission.ErrBusy,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.prepare(t, l)

			_, err := entry.NewRecorder(l, seal.NewBook()).Record(t.Context(), addressed(tc.entry))

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRecorderRecord_KeepsWhoSentTheMessage(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(context.Context) context.Context
		want background.Author
	}{
		{
			name: "nobody said so: a person",
			ctx:  func(ctx context.Context) context.Context { return ctx },
			want: background.AuthorPerson,
		},
		{
			name: "an extension",
			ctx: func(ctx context.Context) context.Context {
				return submission.WithSender(ctx, background.AuthorExtension)
			},
			want: background.AuthorExtension,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			sent := addressed(ledger.Entry{Text: "hi", Delivery: prompt.DeliveryType, Carrier: runnerID})

			_, err := entry.NewRecorder(l, seal.NewBook()).Record(tc.ctx(t.Context()), sent)

			require.NoError(t, err)
			got, ok := state(t, l).Receipt(requestID)
			require.True(t, ok)
			assert.Equal(t, tc.want, got.Sender)
		})
	}
}

func TestRecorderRecord_ASealedChatTakesNoMessage(t *testing.T) {
	l := newLedger()
	seals := seal.NewBook()
	seals.Seal(threadID)

	_, err := entry.NewRecorder(l, seals).Record(t.Context(), addressed(ledger.Entry{Delivery: prompt.DeliveryType, Text: "hi"}))

	require.ErrorIs(t, err, submission.ErrRemoving)
	require.ErrorContains(t, err, "This chat is being removed with its row.")
	_, recorded := state(t, l).Receipt(requestID)
	assert.False(t, recorded)
}
