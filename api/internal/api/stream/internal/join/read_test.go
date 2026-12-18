package join_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeReader struct {
	calls   atomic.Int32
	gate    chan struct{}
	snap    read.ReadSnapshot
	err     error
	panicky bool
}

func (r *fakeReader) Read(
	_ context.Context,
	_ string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	r.calls.Add(1)
	if r.gate != nil {
		<-r.gate
	}
	if r.panicky {
		empty := []int{}
		_ = empty[len(r.snap.Unread)]
	}
	return r.snap, r.err
}

func TestReads_SubscribeSendsTheSnapshotThenSyncs(t *testing.T) {
	reads := join.NewRead(t.Context().Done())
	out := &recordingPusher{}
	src := &fakeReader{snap: read.ReadSnapshot{Frames: []event.Frame{entity("a")}, Cursor: read.ReadCursor{"outbox": 1}}}

	err := reads.Subscribe(t.Context(), spaceScope(), src, join.NewReadJoin(spaceScope(), out))
	reads.Wait()

	require.NoError(t, err)
	assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(out.frames))
}

func TestReads_SubscribeFailures(t *testing.T) {
	tests := []struct {
		name   string
		reader *fakeReader
		limit  int
		code   problem.Code
	}{
		{"reader error", &fakeReader{err: problem.ErrNotFound}, 0, problem.NotFound},
		{"reader panic", &fakeReader{panicky: true}, 0, problem.Internal},
		{"client queue full", &fakeReader{snap: read.ReadSnapshot{Frames: []event.Frame{entity("a")}}}, 1, problem.Unavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := join.NewRead(t.Context().Done())
			out := &recordingPusher{limit: tt.limit}

			err := reads.Subscribe(t.Context(), spaceScope(), tt.reader, join.NewReadJoin(spaceScope(), out))
			reads.Wait()

			require.Error(t, err)
			assert.Equal(t, tt.code, problem.CodeOf(err))
		})
	}
}

func TestReads_SubscribeStopsWaitingWhenTheCallerGoesAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reads := join.NewRead(t.Context().Done())
		src := &fakeReader{gate: make(chan struct{})}
		ctx, cancel := context.WithCancel(t.Context())
		var got error
		var done sync.WaitGroup
		done.Go(func() {
			got = reads.Subscribe(ctx, spaceScope(), src, join.NewReadJoin(spaceScope(), &recordingPusher{}))
		})
		synctest.Wait()

		cancel()
		done.Wait()
		close(src.gate)
		reads.Wait()

		assert.ErrorIs(t, got, context.Canceled)
	})
}

func TestReads_ClosingTheLifetimeCancelsAHungRead(t *testing.T) {
	life, stop := context.WithCancel(t.Context())
	reads := join.NewRead(life.Done())
	src := &blockingReader{}
	var got error
	var done sync.WaitGroup
	done.Go(func() {
		got = reads.Subscribe(t.Context(), spaceScope(), src, join.NewReadJoin(spaceScope(), &recordingPusher{}))
	})

	stop()
	done.Wait()
	reads.Wait()

	assert.ErrorIs(t, got, context.Canceled)
}

type blockingReader struct{}

func (blockingReader) Read(
	ctx context.Context,
	_ string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	<-ctx.Done()
	return read.ReadSnapshot{}, ctx.Err()
}

func TestReads_ConcurrentSubscribersShareOneReadPerBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reads := join.NewRead(t.Context().Done())
		src := &fakeReader{gate: make(chan struct{}), snap: read.ReadSnapshot{Frames: []event.Frame{entity("a")}}}
		outs := []*recordingPusher{{}, {}, {}, {}}
		var done sync.WaitGroup
		subscribeAsync(t, &done, reads, src, outs[0])
		synctest.Wait()
		for _, out := range outs[1:] {
			subscribeAsync(t, &done, reads, src, out)
		}
		synctest.Wait()

		src.gate <- struct{}{}
		synctest.Wait()
		src.gate <- struct{}{}
		done.Wait()
		reads.Wait()

		assert.EqualValues(t, 2, src.calls.Load(), "the first joiner reads alone, the three that arrived mid-read share the next one")
		for _, out := range outs {
			assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(out.frames))
		}
	})
}

func subscribeAsync(
	t *testing.T,
	done *sync.WaitGroup,
	reads *join.Read,
	src read.ReadReader,
	out *recordingPusher,
) {
	t.Helper()
	done.Go(func() {
		assert.NoError(t, reads.Subscribe(t.Context(), spaceScope(), src, join.NewReadJoin(spaceScope(), out)))
	})
}
