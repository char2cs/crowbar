package starter_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"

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

type prompts struct {
	delivered map[string]string
	err       error
}

func (p *prompts) Deliver(
	_ context.Context,
	id string,
	prompt string,
) error {
	if p.err != nil {
		return p.err
	}
	p.delivered[id] = prompt
	return nil
}

func newStarter(
	records *memory,
	sending *prompts,
) starter.Starter {
	return starter.New(
		sending,
		records,
		failer.New(failer.Deps{Records: records}),
	)
}

func pendingThread() record.Record {
	return record.Record{ID: threadID, Prompt: "hello", State: record.StatePending}
}

func TestStarterStart_MovesPendingToReadyAndDeliversThePrompt(t *testing.T) {
	sending := &prompts{delivered: map[string]string{}}

	got, err := newStarter(newMemory(pendingThread()), sending).Start(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, record.StateReady, got.State)
	assert.Equal(t, map[string]string{threadID: "hello"}, sending.delivered)
}

func TestStarterStart_AThreadWithoutAPromptDeliversNothing(t *testing.T) {
	sending := &prompts{delivered: map[string]string{}}
	bare := pendingThread()
	bare.Prompt = ""

	_, err := newStarter(newMemory(bare), sending).Start(t.Context(), threadID)

	require.NoError(t, err)
	assert.Empty(t, sending.delivered)
}

func TestStarterStart_ARepeatDeliversOnce(t *testing.T) {
	sending := &prompts{delivered: map[string]string{}}
	starting := newStarter(newMemory(pendingThread()), sending)
	_, err := starting.Start(t.Context(), threadID)
	require.NoError(t, err)
	delete(sending.delivered, threadID)

	_, err = starting.Start(t.Context(), threadID)

	require.NoError(t, err)
	assert.Empty(t, sending.delivered)
}

func TestStarterStart_AFailedDeliveryFailsTheThreadKeepingThePrompt(t *testing.T) {
	records := newMemory(pendingThread())

	answered, err := newStarter(records, &prompts{delivered: map[string]string{}, err: assert.AnError}).Start(t.Context(), threadID)

	require.ErrorIs(t, err, assert.AnError)
	assert.Equal(t, record.StateFailed, answered.State)
	got, getErr := records.Get(t.Context(), threadID)
	require.NoError(t, getErr)
	assert.Equal(t, record.StateFailed, got.State)
	assert.Equal(t, "hello", got.Prompt)
}

func TestStarterStart_RefusesAFailedThreadAndAMissingOne(t *testing.T) {
	starting := newStarter(newMemory(record.Record{ID: threadID, State: record.StateFailed}), &prompts{delivered: map[string]string{}})

	_, failedErr := starting.Start(t.Context(), threadID)
	_, missingErr := starting.Start(t.Context(), "missing")

	require.ErrorIs(t, failedErr, record.ErrNotPending)
	require.ErrorIs(t, missingErr, record.ErrNotFound)
}
