package cursor_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/cursor"
)

type logSource struct {
	mu   sync.Mutex
	rows int64
	fail error
}

func (s *logSource) Head(
	_ context.Context,
) (
	seq int64,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows, s.fail
}

func (s *logSource) append() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows++
}

func (s *logSource) size() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows
}

func writeUntil(
	stop *atomic.Bool,
	wg *sync.WaitGroup,
	s *logSource,
) {
	defer wg.Done()
	for !stop.Load() {
		s.append()
	}
}

func TestSnapshotLeavesNoGapUnderConcurrentWrites(
	t *testing.T,
) {
	a, b := &logSource{}, &logSource{}
	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Add(2)
	go writeUntil(&stop, &wg, a)
	go writeUntil(&stop, &wg, b)
	defer func() {
		stop.Store(true)
		wg.Wait()
	}()

	for range 200 {
		var seenA, seenB int64
		offsets, err := cursor.Snapshot(
			context.Background(),
			map[string]cursor.Head{"a": a, "b": b},
			func(context.Context) error {
				seenA, seenB = a.size(), b.size()
				return nil
			},
		)
		require.NoError(t, err)
		require.LessOrEqual(t, offsets.Seq("a"), seenA)
		require.LessOrEqual(t, offsets.Seq("b"), seenB)
	}
}

func TestSnapshotErrors(
	t *testing.T,
) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		heads map[string]cursor.Head
		read  func(context.Context) error
	}{
		{"head fails", map[string]cursor.Head{"a": &logSource{fail: boom}}, func(context.Context) error { return nil }},
		{"read fails", map[string]cursor.Head{"a": &logSource{}}, func(context.Context) error { return boom }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, err := cursor.Snapshot(context.Background(), tt.heads, tt.read)
			require.ErrorIs(t, err, boom)
			require.Nil(t, offsets)
		})
	}
}
