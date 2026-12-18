package snapshot_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ snapshot.FeedLedger = struct {
	port.Ledger
	port.LedgerReader
	port.LedgerWindow
}{}

type fakeThreads struct {
	present map[string]bool
	err     error
	absent  int
	calls   int
	mu      sync.Mutex
}

func (f *fakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.err != nil {
		return false, f.err
	}
	if f.absent > 0 && f.calls > f.absent {
		return false, nil
	}
	return f.present[threadID], nil
}

type fakeLedger struct {
	rows    []transcript.AliasLedgerRow
	window  int64
	specs   []snapshot.WindowSpec
	keeps   [][]string
	stateEr error
	readEr  error
}

func (f *fakeLedger) State(
	_ context.Context,
	threadID string,
) (
	st transcript.AliasLedgerState,
	err error,
) {
	if f.stateEr != nil {
		return transcript.AliasLedgerState{}, f.stateEr
	}
	st = transcript.AliasLedgerState{ChatID: threadID}
	for _, row := range f.rows {
		st.Apply(row)
	}
	return st, nil
}

func (f *fakeLedger) Read(
	_ context.Context,
	_ string,
	afterSeq int64,
	limit int,
) (
	out []transcript.AliasLedgerRow,
	err error,
) {
	if f.readEr != nil {
		return nil, f.readEr
	}
	for _, row := range f.rows {
		if row.Seq > afterSeq && len(out) < limit {
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *fakeLedger) Window(
	_ context.Context,
	_ string,
	spec snapshot.WindowSpec,
	keep []string,
) (
	int64,
	error,
) {
	f.specs = append(f.specs, spec)
	f.keeps = append(f.keeps, keep)
	return f.window, nil
}

type fakeDrafts struct {
	deltas []transcript.AliasLedgerFeedDelta
}

func (f fakeDrafts) Snapshot(
	string,
	transcript.AliasLedgerState,
) []transcript.AliasLedgerFeedDelta {
	return f.deltas
}

type fakeBlobs struct {
	data map[string][]byte
}

func (f fakeBlobs) Get(
	ref string,
) (
	[]byte,
	error,
) {
	data, ok := f.data[ref]
	if !ok {
		return nil, snapshot.ErrBlobNotFound
	}
	return data, nil
}

func seqRows(
	from int64,
	to int64,
) (
	rows []transcript.AliasLedgerRow,
) {
	for seq := from; seq <= to; seq++ {
		rows = append(rows, transcript.AliasLedgerRow{ChatID: "t1", Seq: seq, Kind: ledger.KindMarker})
	}
	return rows
}

func seqsOf(
	frames []snapshot.Frame,
) (
	seqs []int64,
) {
	for _, frame := range frames {
		if frame.Row != nil {
			seqs = append(seqs, frame.Row.Seq)
		}
	}
	return seqs
}

func drain(
	out <-chan snapshot.Frame,
) (
	frames []snapshot.Frame,
) {
	for frame := range out {
		frames = append(frames, frame)
	}
	return frames
}

func take(
	t *testing.T,
	out <-chan snapshot.Frame,
	n int,
) (
	frames []snapshot.Frame,
) {
	t.Helper()
	frames = make([]snapshot.Frame, 0, n)
	for range n {
		frame, ok := <-out
		require.True(t, ok, "the feed closed after %d frames: %+v", len(frames), frames)
		frames = append(frames, frame)
	}
	return frames
}

func newFeed(
	rows []transcript.AliasLedgerRow,
	drafts ...transcript.AliasLedgerFeedDelta,
) (
	feed *snapshot.Feed,
	led *fakeLedger,
	threads *fakeThreads,
) {
	led = &fakeLedger{rows: rows}
	threads = &fakeThreads{present: map[string]bool{"t1": true}}
	feed = snapshot.NewFeed(threads, led, fakeBlobs{}, fakeDrafts{deltas: drafts})
	return feed, led, threads
}

func TestFeedSubscribeReplaysAfterSinceThenReadyThenLive(t *testing.T) {
	feed, _, _ := newFeed(seqRows(1, 3))
	out, err := feed.Subscribe(t.Context(), "t1", 1, 0)
	require.NoError(t, err)

	frames := take(t, out, 3)
	feed.Appended("t1", seqRows(4, 4))
	frames = append(frames, take(t, out, 1)...)

	assert.Equal(t, []int64{2, 3, 4}, seqsOf(frames))
	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameReady, Seq: 3}, frames[2])
}

func TestFeedSubscribeDraftsFollowReady(t *testing.T) {
	draft := transcript.AliasLedgerFeedDelta{ID: "m1", Stream: "answer", N: 2, Text: "ab", Replace: true}
	feed, _, _ := newFeed(seqRows(1, 1), draft)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)

	frames := take(t, out, 3)

	assert.Equal(t, snapshot.FrameRow, frames[0].Type)
	assert.Equal(t, snapshot.FrameReady, frames[1].Type)
	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameDelta, Delta: &draft}, frames[2])
}

func TestFeedSubscribeWindowOpensOnTheNewestRowsAndSaysWhere(t *testing.T) {
	tests := []struct {
		name        string
		windowBytes int64
		wantCap     int64
	}{
		{"without a bytes window rows stay whole", 0, 0},
		{"with a bytes window rows are previewed", 5000, 8 << 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed, led, _ := newFeed(seqRows(1, 9))
			led.window = 6

			out, err := feed.Subscribe(t.Context(), "t1", -1, tc.windowBytes)
			require.NoError(t, err)
			frames := take(t, out, 4)

			assert.Equal(t, []int64{7, 8, 9}, seqsOf(frames))
			assert.Equal(t, []int64{6, 0, 0}, []int64{frames[0].From, frames[1].From, frames[2].From})
			assert.Equal(t, snapshot.Frame{Type: snapshot.FrameReady, Seq: 9}, frames[3])
			assert.Equal(t, []snapshot.WindowSpec{{Rows: 1, Bytes: tc.windowBytes, PreviewCap: tc.wantCap}}, led.specs)
		})
	}
}

func TestFeedSubscribeWindowKeepsTheTurnsOfOpenWork(t *testing.T) {
	turn, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", ledger.TurnStarted{RequestID: "T1"})
	require.NoError(t, err)
	turn.ChatID, turn.Seq = "t1", 1
	feed, led, _ := newFeed([]transcript.AliasLedgerRow{turn})

	out, err := feed.Subscribe(t.Context(), "t1", -1, 0)
	require.NoError(t, err)
	take(t, out, 2)

	assert.Equal(t, [][]string{{"T1"}}, led.keeps)
}

func TestFeedSubscribeSinceBeyondTheHeadResyncsFromTheHead(t *testing.T) {
	feed, _, _ := newFeed(seqRows(1, 2))

	out, err := feed.Subscribe(t.Context(), "t1", 5, 0)

	require.NoError(t, err)
	assert.Equal(t, []snapshot.Frame{{Type: snapshot.FrameResync, Seq: 2}}, drain(out))
}

func TestFeedSubscribeUnknownThreadIsNotFound(t *testing.T) {
	feed, _, _ := newFeed(nil)

	_, err := feed.Subscribe(t.Context(), "nope", 0, 0)

	require.ErrorIs(t, err, snapshot.ErrThreadNotFound)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestFeedSubscribeThreadPresenceErrorIsReturned(t *testing.T) {
	feed, _, threads := newFeed(nil)
	threads.err = errors.New("store down")

	_, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.ErrorIs(t, err, threads.err)
}

func TestFeedSubscribeLedgerHeadErrorFailsTheFeed(t *testing.T) {
	feed, led, _ := newFeed(nil)
	led.stateEr = errors.New("head gone")

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []snapshot.Frame{{Type: snapshot.FrameFailed}}, drain(out))
}

func TestFeedAnnounceDeliversTheThreadsLiveStateToItsSubscribers(t *testing.T) {
	feed, _, _ := newFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-out
	other, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-other
	live := snapshot.Thread{Record: record.Record{ID: "t1"}, Phase: phase.PhaseLive, Version: 3}

	feed.Announce(snapshot.Announcement{Thread: live})
	feed.Announce(snapshot.Announcement{Thread: snapshot.Thread{Record: record.Record{ID: "t1"}}, Deleted: true})

	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameLive, Live: &live}, <-out)
	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameLive, Live: &live}, <-other)
}
