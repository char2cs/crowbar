package retrier_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/retrier"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

const threadID = "t1"

type memory struct {
	rows map[string]record.Record
}

func newMemory(
	seed ...record.Record,
) (
	m *memory,
) {
	m = &memory{rows: map[string]record.Record{}}
	for _, row := range seed {
		m.rows[row.ID] = row
	}
	return m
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
	return next, nil
}

func TestRetrierRetry_ReturnsAFailedThreadToPendingKeepingThePrompt(t *testing.T) {
	retrying := retrier.New(retrier.Deps{Records: newMemory(record.Record{
		ID: threadID, Prompt: "hello", State: record.StateFailed, Reason: "boom",
	})})

	pending, err := retrying.Retry(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, record.StatePending, pending.State)
	assert.Empty(t, pending.Reason)
	assert.Equal(t, "hello", pending.Prompt)
}

func TestRetrierRetry_RefusesAThreadThatDidNotFail(t *testing.T) {
	retrying := retrier.New(retrier.Deps{Records: newMemory(record.Record{ID: threadID, State: record.StatePending})})

	_, err := retrying.Retry(t.Context(), threadID)
	_, missing := retrying.Retry(t.Context(), "missing")

	require.ErrorIs(t, err, record.ErrNotFailed)
	require.ErrorIs(t, missing, record.ErrNotFound)
}
