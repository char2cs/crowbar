package feedfix

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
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
	Rows          []transcript.AliasLedgerRow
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
	st transcript.AliasLedgerState,
	err error,
) {
	if f.StateEr != nil {
		return transcript.AliasLedgerState{}, f.StateEr
	}
	st = transcript.AliasLedgerState{ChatID: threadID}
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
	out []transcript.AliasLedgerRow,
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
	deltas []transcript.AliasLedgerFeedDelta
}

func (f FakeDrafts) Snapshot(
	string,
	transcript.AliasLedgerState,
) []transcript.AliasLedgerFeedDelta {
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
	rows []transcript.AliasLedgerRow,
) {
	for seq := from; seq <= to; seq++ {
		rows = append(rows, transcript.AliasLedgerRow{ChatID: "t1", Seq: seq, Kind: ledger.KindMarker})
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
	rows []transcript.AliasLedgerRow,
	drafts ...transcript.AliasLedgerFeedDelta,
) (
	feedValue *feed.Feed,
	led *FakeLedger,
	threads *FakeThreads,
) {
	led = &FakeLedger{Rows: rows}
	threads = &FakeThreads{StubbedPresent: map[string]bool{"t1": true}}
	feedValue = feed.NewFeed(threads, led, FakeBlobs{}, FakeDrafts{deltas: drafts})
	return feedValue, led, threads
}
