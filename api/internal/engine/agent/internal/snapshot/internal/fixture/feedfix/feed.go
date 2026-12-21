package feedfix

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feedrole"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
)

type FakeThreads struct {
	StubbedPresent map[string]bool
	Err            error
	Absent         int
	calls          int
	mu             sync.Mutex
}

func (f *FakeThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.Err != nil {
		return false, f.Err
	}
	if f.Absent > 0 && f.calls > f.Absent {
		return false, nil
	}
	return f.StubbedPresent[threadID], nil
}

type FakeLedger struct {
	Rows          []ledger.Row
	StubbedWindow int64
	Specs         []frame.WindowSpec
	Keeps         [][]string
	StateEr       error
	ReadEr        error
}

func (f *FakeLedger) State(
	_ context.Context,
	threadID string,
) (
	st ledger.State,
	err error,
) {
	if f.StateEr != nil {
		return ledger.State{}, f.StateEr
	}
	st = ledger.State{ChatID: threadID}
	for _, row := range f.Rows {
		st.Apply(row)
	}
	return st, nil
}

func (f *FakeLedger) Read(
	_ context.Context,
	_ string,
	afterSeq int64,
	limit int,
) (
	out []ledger.Row,
	err error,
) {
	if f.ReadEr != nil {
		return nil, f.ReadEr
	}
	for _, row := range f.Rows {
		if row.Seq > afterSeq && len(out) < limit {
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *FakeLedger) Window(
	_ context.Context,
	_ string,
	spec frame.WindowSpec,
	keep []string,
) (
	int64,
	error,
) {
	f.Specs = append(f.Specs, spec)
	f.Keeps = append(f.Keeps, keep)
	return f.StubbedWindow, nil
}

type FakeDrafts struct {
	deltas []session.FeedDelta
}

func (f FakeDrafts) Snapshot(
	string,
	ledger.State,
) []session.FeedDelta {
	return f.deltas
}

type FakeBlobs struct {
	Data map[string][]byte
}

func (f FakeBlobs) Get(
	ref string,
) (
	[]byte,
	error,
) {
	data, ok := f.Data[ref]
	if !ok {
		return nil, frame.ErrBlobNotFound
	}
	return data, nil
}

func SeqRows(
	from int64,
	to int64,
) (
	rows []ledger.Row,
) {
	for seq := from; seq <= to; seq++ {
		rows = append(rows, ledger.Row{ChatID: "t1", Seq: seq, Kind: ledger.KindMarker})
	}
	return rows
}

func SeqsOf(
	frames []frame.Frame,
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

func Drain(
	out <-chan frame.Frame,
) (
	frames []frame.Frame,
) {
	for frame := range out {
		frames = append(frames, frame)
	}
	return frames
}

func Take(
	t *testing.T,
	out <-chan frame.Frame,
	n int,
) (
	frames []frame.Frame,
) {
	t.Helper()
	frames = make([]frame.Frame, 0, n)
	for range n {
		frame, ok := <-out
		require.True(t, ok, "the feed closed after %d frames: %+v", len(frames), frames)
		frames = append(frames, frame)
	}
	return frames
}

func NewFeed(
	rows []ledger.Row,
	drafts ...session.FeedDelta,
) (
	feedValue Fed,
	led *FakeLedger,
	threads *FakeThreads,
) {
	led = &FakeLedger{Rows: rows}
	threads = &FakeThreads{StubbedPresent: map[string]bool{"t1": true}}
	streaming, reading, publishing := feed.NewFeed(threads, led, FakeBlobs{}, FakeDrafts{deltas: drafts})
	return Fed{Streaming: streaming, Reading: reading, Publishing: publishing}, led, threads
}

type Fed struct {
	feedrole.Streaming
	feedrole.Reading
	feedrole.Publishing
}
