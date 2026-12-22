package failer_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

const threadID = "t1"

type memory struct {
	rows    map[string]record.Record
	applied int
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
	m.applied++
	return next, nil
}

func pendingThread() record.Record {
	return record.Record{ID: threadID, SpaceID: "s1", Cwd: "/space/wt", Prompt: "hello", State: record.StatePending}
}

func TestFailerFail_ShowsTheFailureInPlaceKeepingThePrompt(t *testing.T) {
	failing := failer.New(failer.Deps{Records: newMemory(pendingThread())})

	got, err := failing.Fail(t.Context(), threadID, "no directory")

	require.NoError(t, err)
	assert.Equal(t, record.StateFailed, got.State)
	assert.Equal(t, "no directory", got.Reason)
	assert.Equal(t, "hello", got.Prompt)
	assert.Equal(t, "/space/wt", got.Cwd)
}

func TestFailerFail_ARepeatKeepsTheFirstReason(t *testing.T) {
	records := newMemory(pendingThread())
	failing := failer.New(failer.Deps{Records: records})
	_, err := failing.Fail(t.Context(), threadID, "first")
	require.NoError(t, err)
	applied := records.applied

	got, err := failing.Fail(t.Context(), threadID, "second")

	require.NoError(t, err)
	assert.Equal(t, "first", got.Reason)
	assert.Equal(t, applied, records.applied)
}

func TestFailerFail_AMissingThread(t *testing.T) {
	failing := failer.New(failer.Deps{Records: newMemory()})

	_, err := failing.Fail(t.Context(), "missing", "x")

	require.ErrorIs(t, err, record.ErrNotFound)
}
