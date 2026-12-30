package starter_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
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
	sender    background.Author
	err       error
}

func (p *prompts) Deliver(
	ctx context.Context,
	id string,
	prompt string,
) error {
	if p.err != nil {
		return p.err
	}
	p.delivered[id] = prompt
	p.sender = submission.SenderOf(ctx)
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

	got, err := starting.Start(t.Context(), threadID)

	require.ErrorIs(t, err, record.ErrStarted)
	assert.Equal(t, record.StateReady, got.State)
	assert.Empty(t, sending.delivered)
}

type caller struct{}

type heldRead struct {
	*memory

	mu      sync.Mutex
	read    sync.WaitGroup
	release map[string]chan struct{}
	held    map[string]bool
}

func (h *heldRead) Get(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	name, _ := ctx.Value(caller{}).(string)
	h.mu.Lock()
	row, err := h.memory.Get(ctx, id)
	first := !h.held[name]
	h.held[name] = true
	h.mu.Unlock()
	if first {
		h.read.Done()
		<-h.release[name]
	}
	return row, err
}

func (h *heldRead) Apply(
	ctx context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.memory.Apply(ctx, c)
}

type counted struct {
	mu    sync.Mutex
	times int
}

func (c *counted) Deliver(
	context.Context,
	string,
	string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.times++
	return nil
}

type startOrder struct {
	name   string
	first  string
	second string
}

func (o startOrder) check(
	t *testing.T,
) {
	records := &heldRead{
		memory:  newMemory(pendingThread()),
		release: map[string]chan struct{}{o.first: make(chan struct{}), o.second: make(chan struct{})},
		held:    map[string]bool{},
	}
	sending := &counted{}
	starting := starter.New(sending, records, failer.New(failer.Deps{Records: records}))
	answers := map[string]chan error{o.first: make(chan error, 1), o.second: make(chan error, 1)}
	records.read.Add(2)
	for name, answered := range answers {
		go answerAs(context.WithValue(t.Context(), caller{}, name), starting, answered)
	}
	records.read.Wait()

	close(records.release[o.first])
	require.NoError(t, <-answers[o.first])
	close(records.release[o.second])

	require.ErrorIs(t, <-answers[o.second], record.ErrStarted)
	assert.Equal(t, 1, sending.times)
}

func answerAs(
	ctx context.Context,
	starting starter.Starter,
	answered chan<- error,
) {
	got, err := starting.Start(ctx, threadID)
	if got.State != record.StateReady {
		err = record.ErrNotPending
	}
	answered <- err
}

func TestStarterStart_TwoCallersThatBothReadAPendingThreadStartItOnce(t *testing.T) {
	tests := []startOrder{
		{name: "the retry starts it first", first: "retry", second: "folder change"},
		{name: "the folder change starts it first", first: "folder change", second: "retry"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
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

func TestStarterStart_AnswersAFailedThreadWithItsReasonAndRefusesAMissingOne(t *testing.T) {
	failedThread := record.Record{ID: threadID, State: record.StateFailed, Reason: "no directory"}
	starting := newStarter(newMemory(failedThread), &prompts{delivered: map[string]string{}})

	answered, failedErr := starting.Start(t.Context(), threadID)
	_, missingErr := starting.Start(t.Context(), "missing")

	require.Error(t, failedErr)
	assert.Equal(t, problem.Problem{Code: problem.Conflict, Message: "no directory"}, problem.Of(failedErr))
	assert.Equal(t, record.StateFailed, answered.State)
	require.ErrorIs(t, missingErr, record.ErrNotFound)
}

func TestStarterStart_ACallerThatLosesToAFailedDeliveryIsToldItsReason(t *testing.T) {
	records := &heldRead{
		memory:  newMemory(pendingThread()),
		release: map[string]chan struct{}{"late": make(chan struct{})},
		held:    map[string]bool{"": true},
	}
	failure := problem.New(problem.Unavailable, "provider is gone")
	sending := &prompts{delivered: map[string]string{}, err: failure}
	starting := starter.New(sending, records, failer.New(failer.Deps{Records: records}))
	lateContext := context.WithValue(t.Context(), caller{}, "late")
	late := make(chan error, 1)
	records.read.Add(1)
	go func() {
		_, err := starting.Start(lateContext, threadID)
		late <- err
	}()
	records.read.Wait()

	_, firstErr := starting.Start(t.Context(), threadID)
	close(records.release["late"])
	lateErr := <-late

	require.ErrorIs(t, firstErr, failure)
	require.Error(t, lateErr)
	assert.Equal(t, "provider is gone", problem.Of(lateErr).Message)
}

type heldPrompts struct {
	delivering chan struct{}
	delivery   chan error
}

func (p *heldPrompts) Deliver(
	context.Context,
	string,
	string,
) error {
	close(p.delivering)
	return <-p.delivery
}

func TestStarterStart_ACallerDuringTheDeliveryIsToldTheThreadIsStarted(t *testing.T) {
	records := &heldRead{memory: newMemory(pendingThread()), held: map[string]bool{"": true}}
	sending := &heldPrompts{delivering: make(chan struct{}), delivery: make(chan error)}
	starting := starter.New(sending, records, failer.New(failer.Deps{Records: records}))
	ctx := t.Context()
	first := make(chan error, 1)
	go func() {
		_, err := starting.Start(ctx, threadID)
		first <- err
	}()
	<-sending.delivering

	_, err := starting.Start(ctx, threadID)

	require.ErrorIs(t, err, record.ErrStarted)
	sending.delivery <- assert.AnError
	require.ErrorIs(t, <-first, assert.AnError)
}

func TestStarterStart_TheFirstMessageIsSentByWhoeverMadeTheThread(t *testing.T) {
	tests := []struct {
		name    string
		creator string
		want    background.Author
	}{
		{name: "a person", want: background.AuthorPerson},
		{name: "an extension", creator: "git", want: background.AuthorExtension},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sending := &prompts{delivered: map[string]string{}}
			thread := pendingThread()
			thread.CreatedBy = tc.creator

			_, err := newStarter(newMemory(thread), sending).Start(t.Context(), threadID)

			require.NoError(t, err)
			assert.Equal(t, tc.want, sending.sender)
		})
	}
}
