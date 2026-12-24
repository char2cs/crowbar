package remover_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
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

type world struct {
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
	w.removing = remover.New(
		w.records,
		w.running,
		w.stopper,
		subtree{"root": {"root", "child"}},
	)
	return w
}

func TestRemoverDelete_RemovesTheThreadAndItsSubThreads(t *testing.T) {
	w := newWorld("root", "child", "other")

	ids, err := w.removing.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	assert.Equal(t, []string{"root", "child"}, w.records.forgotten)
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
