package feed_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
)

type failingBlobs struct {
	Err error
}

func (f failingBlobs) Get(
	string,
) (
	[]byte,
	error,
) {
	return nil, f.Err
}

func requireOutcome(
	t *testing.T,
	err error,
	wantErr error,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
}

func TestFeedBlobReadsARefOfAKnownThread(t *testing.T) {
	ref := "sha256:" + strings.Repeat("ab", 32)
	absent := "sha256:" + strings.Repeat("0", 64)
	short := strings.TrimPrefix(ref, "sha256:")
	upper := "sha256:" + strings.Repeat("AB", 32)
	tests := []struct {
		name     string
		threadID string
		ref      string
		wantErr  error
	}{
		{"a stored ref", "t1", ref, nil},
		{"an unknown thread", "nope", ref, frame.ErrThreadNotFound},
		{"a ref nothing is stored under", "t1", absent, frame.ErrBlobNotFound},
		{"a ref without its prefix", "t1", short, problem.ErrInvalidArgument},
		{"an uppercase digest", "t1", upper, problem.ErrInvalidArgument},
		{"a short digest", "t1", "sha256:ab", problem.ErrInvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, subject, _ := feed.NewFeed(
				&FakeThreads{StubbedPresent: map[string]bool{"t1": true}},
				&FakeLedger{},
				FakeBlobs{Data: map[string][]byte{ref: []byte(`{"command":"ls"}`)}},
				FakeDrafts{},
			)

			got, err := subject.Blob(t.Context(), tc.threadID, tc.ref)

			requireOutcome(t, err, tc.wantErr)
			assert.Equal(t, tc.wantErr == nil, len(got) > 0)
		})
	}
}

func TestFeedBlobStoreFailureIsWrapped(t *testing.T) {
	boom := errors.New("disk gone")
	_, subject, _ := feed.NewFeed(
		&FakeThreads{StubbedPresent: map[string]bool{"t1": true}},
		&FakeLedger{},
		failingBlobs{Err: boom},
		FakeDrafts{},
	)

	_, err := subject.Blob(t.Context(), "t1", "sha256:"+strings.Repeat("a", 64))

	require.ErrorIs(t, err, boom)
}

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
) (
	int64,
	error,
) {
	f.Specs = append(f.Specs, spec)
	return f.StubbedWindow, nil
}

func (f *FakeLedger) Earlier(
	_ context.Context,
	_ string,
	turnIDs []string,
	upto int64,
	limit int,
) (
	out []ledger.Row,
	err error,
) {
	for _, row := range slices.Backward(f.Rows) {
		told := row.Seq <= upto && slices.Contains(turnIDs, row.TurnID)
		if told {
			out = append(out, row)
		}
	}
	return out[:min(limit, len(out))], nil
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
	for _, rowFrame := range frames {
		if rowFrame.Row != nil {
			seqs = append(seqs, rowFrame.Row.Seq)
		}
	}
	return seqs
}

func Drain(
	out <-chan frame.Frame,
) (
	frames []frame.Frame,
) {
	for rowFrame := range out {
		frames = append(frames, rowFrame)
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
		rowFrame, ok := <-out
		require.True(t, ok, "the feed closed after %d frames: %+v", len(frames), frames)
		frames = append(frames, rowFrame)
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
	access.Streaming
	access.Reading
	access.Publishing
}
