package remover_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remover"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memory struct {
	rows      map[string]bool
	forgotten []string
}

func (m *memory) Forget(
	_ context.Context,
	id string,
) error {
	if !m.rows[id] {
		return record.ErrNotFound
	}
	delete(m.rows, id)
	m.forgotten = append(m.forgotten, id)
	return nil
}

type running map[string]bool

func (r running) Is(
	threadID string,
) bool {
	return r[threadID]
}

type stopper struct {
	running        running
	records        *memory
	stopped        []string
	forgottenFirst []int
}

func (s *stopper) Stop(
	_ context.Context,
	id string,
) error {
	s.stopped = append(s.stopped, id)
	s.forgottenFirst = append(s.forgottenFirst, len(s.records.forgotten))
	delete(s.running, id)
	return nil
}

type subtree map[string][]string

func (s subtree) Subtree(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	if members, ok := s[id]; ok {
		return members, nil
	}
	return []string{id}, nil
}

type dormancy struct {
	records        *memory
	forgottenFirst []int
	err            error
}

func (d *dormancy) AwaitDormant(
	context.Context,
	string,
) (
	model.Runner,
	bool,
	error,
) {
	d.forgottenFirst = append(d.forgottenFirst, len(d.records.forgotten))
	return model.Runner{}, false, d.err
}

type opening struct {
	parks     exclusion.Parks
	records   *memory
	opened    chan int
	inside    bool
	stoppedBy *stopper
}

func (o *opening) Stop(
	ctx context.Context,
	id string,
) error {
	if !o.inside {
		o.inside = true
		started := make(chan struct{})
		go func() {
			close(started)
			_, closePark := o.parks.Open(context.WithoutCancel(ctx), "root")
			defer closePark()
			o.opened <- len(o.records.forgotten)
		}()
		<-started
	}
	return o.stoppedBy.Stop(ctx, id)
}

type world struct {
	dormancy *dormancy
	records  *memory
	running  running
	stopper  *stopper
	removing remover.Remover
}

func newWorld(
	ids ...string,
) (
	w *world,
) {
	w = &world{records: &memory{rows: map[string]bool{}}, running: running{}}
	for _, id := range ids {
		w.records.rows[id] = true
	}
	w.stopper = &stopper{running: w.running, records: w.records}
	w.dormancy = &dormancy{records: w.records}
	w.removing = remover.New(
		w.records,
		w.running,
		w.stopper,
		subtree{"root": {"root", "child"}},
		exclusion.NewParks(),
		w.dormancy,
	)
	return w
}

func TestRemoverDelete_RemovesTheThreadAndItsSubThreads(t *testing.T) {
	w := newWorld("root", "child", "other")

	ids, err := w.removing.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	assert.Equal(t, []string{"child", "root"}, w.records.forgotten)
	assert.True(t, w.records.rows["other"])
}

func TestRemoverDelete_EndsEveryIdleAgentBeforeForgettingItsThread(t *testing.T) {
	w := newWorld("root", "child", "other")

	_, err := w.removing.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, w.stopper.stopped)
	assert.Equal(t, []int{0, 0}, w.stopper.forgottenFirst)
}

func TestRemoverDelete_RefusesWhileAnyThreadInTheSubtreeIsWorking(t *testing.T) {
	w := newWorld("root", "child")
	w.running["child"] = true

	ids, err := w.removing.Delete(t.Context(), "root")

	assert.Empty(t, ids)
	require.ErrorIs(t, err, record.ErrSubtreeWorking)
	assert.Empty(t, w.records.forgotten)
	assert.Empty(t, w.stopper.stopped)
}

func TestRemoverDeleteStopping_StopsEveryThreadThenDeletes(t *testing.T) {
	w := newWorld("root", "child")
	w.running["child"] = true

	ids, err := w.removing.DeleteStopping(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	assert.Equal(t, []string{"root", "child"}, w.stopper.stopped)
	assert.Empty(t, w.records.rows)
}

func TestRemoverDelete_ARepeatIsHarmless(t *testing.T) {
	w := newWorld("t1")
	_, first := w.removing.Delete(t.Context(), "t1")

	_, again := w.removing.Delete(t.Context(), "t1")

	require.NoError(t, first)
	require.NoError(t, again)
	assert.Equal(t, []string{"t1"}, w.records.forgotten)
}

func TestRemoverDelete_ForgetsNothingUntilEveryAgentHasExited(t *testing.T) {
	w := newWorld("root", "child")

	_, err := w.removing.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []int{0, 0}, w.dormancy.forgottenFirst)
}

func TestRemoverDelete_KeepsTheThreadsWhenAnExitCannotBeAwaited(t *testing.T) {
	w := newWorld("root", "child")
	w.dormancy.err = context.Canceled

	_, err := w.removing.Delete(t.Context(), "root")

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, w.records.forgotten)
}

func TestRemoverDelete_HoldsBackNewWorkOnTheParentUntilItIsGone(t *testing.T) {
	w := newWorld("root", "child")
	parks := exclusion.NewParks()
	stops := &opening{parks: parks, records: w.records, opened: make(chan int, 1), stoppedBy: w.stopper}
	removing := remover.New(w.records, w.running, stops, subtree{"root": {"root", "child"}}, parks, w.dormancy)

	_, err := removing.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, 2, <-stops.opened)
}

func TestRemoverDeleteUnless_AsksAfterEveryAgentHasExitedAndBeforeForgetting(t *testing.T) {
	w := newWorld("root", "child")
	var askedAt [][2]int
	ask := func(
		context.Context,
		string,
	) (
		bool,
		error,
	) {
		askedAt = append(askedAt, [2]int{len(w.dormancy.forgottenFirst), len(w.records.forgotten)})
		return false, nil
	}

	kept, err := w.removing.DeleteUnless(t.Context(), "root", ask)

	require.NoError(t, err)
	assert.False(t, kept)
	assert.Equal(t, [][2]int{{2, 0}, {2, 0}}, askedAt)
	assert.Empty(t, w.records.rows)
}

func TestRemoverDeleteUnless_ForgetsNothing(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		busy    string
		kept    []string
		failure error
		want    bool
		err     error
	}{
		{name: "when the thread is kept", kept: []string{"root"}, want: true},
		{name: "when a sub-thread is kept", kept: []string{"child"}, want: true},
		{name: "when the question fails", failure: boom, err: boom},
		{name: "while one of them works", busy: "child", err: record.ErrSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld("root", "child")
			w.running[tc.busy] = true

			kept, err := w.removing.DeleteUnless(t.Context(), "root", answering(tc.kept, tc.failure))

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.want, kept)
			assert.Empty(t, w.records.forgotten)
		})
	}
}

func answering(
	kept []string,
	failure error,
) func(context.Context, string) (bool, error) {
	return func(
		_ context.Context,
		id string,
	) (
		bool,
		error,
	) {
		return slices.Contains(kept, id), failure
	}
}
