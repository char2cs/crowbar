package recoverer_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recoverer"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memory struct {
	rows    map[string]record.Record
	applied int
}

func (m *memory) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	row, ok := m.rows[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return row, nil
}

func (m *memory) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	var current *record.Record
	if row, ok := m.rows[c.AggregateID()]; ok {
		current = &row
	}
	if err := c.Validate(current); err != nil {
		return record.Record{}, err
	}
	next := c.EmitEvent(current)
	m.rows[c.AggregateID()] = next
	m.applied++
	return next, nil
}

func (m *memory) List(
	context.Context,
) (
	rows []record.Record,
	err error,
) {
	rows = make([]record.Record, 0, len(m.rows))
	for _, row := range m.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

type operations []string

func (o operations) OpenCreates(
	context.Context,
) (
	[]string,
	error,
) {
	return o, nil
}

func newRecoverer(
	records *memory,
	open operations,
) *recoverer.Recoverer {
	return recoverer.New(recoverer.Deps{
		Operations: open,
		Records:    records,
		Failer:     failer.New(failer.Deps{Records: records}),
	})
}

func seeded() *memory {
	return &memory{rows: map[string]record.Record{
		"open":         {ID: "open", Prompt: "hello", State: record.StatePending},
		"no-operation": {ID: "no-operation", Prompt: "hello", State: record.StatePending},
		"started":      {ID: "started", Prompt: "hello", State: record.StateReady},
	}}
}

func TestRecovererRecover_FailsPendingThreadsWithAnOpenCreateKeepingThePrompt(t *testing.T) {
	records := seeded()

	require.NoError(t, newRecoverer(records, operations{"open", "started", "never-minted"}).Recover(t.Context()))

	failed, err := records.Get(t.Context(), "open")
	require.NoError(t, err)
	assert.Equal(t, record.StateFailed, failed.State)
	assert.Equal(t, recoverer.RestartReason, failed.Reason)
	assert.Equal(t, "hello", failed.Prompt)
	untouched, err := records.Get(t.Context(), "no-operation")
	require.NoError(t, err)
	assert.Equal(t, record.StatePending, untouched.State)
	ready, err := records.Get(t.Context(), "started")
	require.NoError(t, err)
	assert.Equal(t, record.StateReady, ready.State)
}

func TestRecovererRecover_NeverMintsAMissingThread(t *testing.T) {
	records := &memory{rows: map[string]record.Record{}}

	require.NoError(t, newRecoverer(records, operations{"never-minted"}).Recover(t.Context()))

	_, err := records.Get(t.Context(), "never-minted")
	require.ErrorIs(t, err, record.ErrNotFound)
}

func TestRecovererRecover_ARepeatChangesNothing(t *testing.T) {
	records := seeded()
	recovering := newRecoverer(records, operations{"open"})
	require.NoError(t, recovering.Recover(t.Context()))
	applied := records.applied

	require.NoError(t, recovering.Recover(t.Context()))

	assert.Equal(t, applied, records.applied)
}
