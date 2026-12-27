package viewer_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/viewer"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type fakeEmitter struct {
	mu    sync.Mutex
	err   error
	facts []event.Fact
}

func (f *fakeEmitter) Append(
	ctx context.Context,
	fact event.Fact,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if f.err != nil {
		return f.err
	}
	f.facts = append(f.facts, fact)
	return nil
}

type fakeRuns struct {
	calls []string
}

func (f *fakeRuns) Viewed(
	threadID string,
) {
	f.calls = append(f.calls, "viewed:"+threadID)
}

func (f *fakeRuns) Unviewed(
	ctx context.Context,
	threadID string,
) {
	f.calls = append(f.calls, "unviewed:"+threadID)
	if ctx.Err() != nil {
		f.calls = append(f.calls, "cancelled")
	}
}

func TestViewers_StartOpensTheThreadAndMarksItViewed(t *testing.T) {
	emitter, runs := &fakeEmitter{}, &fakeRuns{}

	require.NoError(t, viewer.New(runs, emitter).Start(t.Context(), "th1"))

	require.Len(t, emitter.facts, 1)
	assert.Equal(t, event.ThreadOpened, emitter.facts[0].Name)
	assert.Equal(t, "th1", emitter.facts[0].Target)
	assert.NotEmpty(t, emitter.facts[0].ID)
	assert.Equal(t, []string{"viewed:th1"}, runs.calls)
}

func TestViewers_StartFailureLeavesTheThreadUnviewed(t *testing.T) {
	boom := errors.New("boom")
	emitter, runs := &fakeEmitter{err: boom}, &fakeRuns{}

	err := viewer.New(runs, emitter).Start(t.Context(), "th1")

	require.ErrorIs(t, err, boom)
	assert.Empty(t, runs.calls)
}

func TestViewers_StopClosesTheThreadEvenWhenTheClientContextIsGone(t *testing.T) {
	emitter, runs := &fakeEmitter{}, &fakeRuns{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	viewer.New(runs, emitter).Stop(ctx, "th1")

	assert.Equal(t, []string{"unviewed:th1"}, runs.calls)
	require.Len(t, emitter.facts, 1)
	assert.Equal(t, event.ThreadClosed, emitter.facts[0].Name)
	assert.Equal(t, "th1", emitter.facts[0].Target)
	assert.NotEmpty(t, emitter.facts[0].ID)
}

func TestViewers_StopUnviewsEvenWhenTheFactIsRefused(t *testing.T) {
	runs := &fakeRuns{}

	viewer.New(runs, &fakeEmitter{err: errors.New("boom")}).Stop(t.Context(), "th1")

	assert.Equal(t, []string{"unviewed:th1"}, runs.calls)
}
