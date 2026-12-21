package ledgerlock_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
)

type memoryLedger struct {
	Err    error
	called []string
}

func (m *memoryLedger) Do(
	_ context.Context,
	chatID string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	m.called = append(m.called, chatID)
	if m.Err != nil {
		return nil, ledger.State{}, m.Err
	}
	rows, err := decide(ledger.State{})
	return rows, ledger.State{}, err
}

func (m *memoryLedger) Append(
	context.Context,
	string,
	...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	return nil, ledger.State{}, nil
}

func (m *memoryLedger) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	return ledger.State{}, nil
}

func twoRows(
	ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return []ledger.Row{{Seq: 1}, {Seq: 2}}, nil
}

func noRows(
	ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func TestLockWriterDo(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name       string
		store      *memoryLedger
		decide     func(ledger.State) ([]ledger.Row, error)
		wantRows   int
		wantErr    error
		wantCalled int
	}{
		{name: "rows the decision returns come back", store: &memoryLedger{}, decide: twoRows, wantRows: 2, wantCalled: 1},
		{name: "a store failure is wrapped", store: &memoryLedger{Err: boom}, decide: noRows, wantErr: boom, wantCalled: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writer := ledgerlock.NewLockWriter(tc.store, exclusion.NewLocks())

			rows, err := writer.Do(t.Context(), "chat-1", tc.decide)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Len(t, rows, tc.wantRows)
			assert.Len(t, tc.store.called, tc.wantCalled)
		})
	}
}

func TestLockWriterDoRefusesAnEndedContext(t *testing.T) {
	store := &memoryLedger{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	rows, err := ledgerlock.NewLockWriter(store, exclusion.NewLocks()).Do(ctx, "chat-1", noRows)

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, rows)
	assert.Empty(t, store.called)
}
