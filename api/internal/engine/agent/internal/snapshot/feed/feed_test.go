package feed_test

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/window"
)

var _ frame.FeedLedger = struct {
	ledgerport.Ledger
	ledgerport.Reader
	window.Trimmer
}{}

func TestFeedSubscribeReplaysAfterSinceThenReadyThenLive(t *testing.T) {
	feed, _, _ := NewFeed(SeqRows(1, 3))
	out, err := feed.Subscribe(t.Context(), "t1", 1, 0)
	require.NoError(t, err)

	frames := Take(t, out, 3)
	feed.Appended("t1", SeqRows(4, 4))
	frames = append(frames, Take(t, out, 1)...)

	assert.Equal(t, []int64{2, 3, 4}, SeqsOf(frames))
	assert.Equal(t, frame.Frame{Type: frame.Ready, Seq: 3}, frames[2])
}

func TestFeedSubscribeDraftsFollowReady(t *testing.T) {
	draft := session.FeedDelta{ID: "m1", Stream: "answer", N: 2, Text: "ab", Replace: true}
	feed, _, _ := NewFeed(SeqRows(1, 1), draft)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)

	frames := Take(t, out, 3)

	assert.Equal(t, frame.Row, frames[0].Type)
	assert.Equal(t, frame.Ready, frames[1].Type)
	assert.Equal(t, frame.Frame{Type: frame.Delta, Delta: &draft}, frames[2])
}

func TestFeedSubscribeWindowOpensOnTheNewestRowsAndSaysWhere(t *testing.T) {
	tests := []struct {
		name        string
		windowBytes int64
		wantCap     ledger.PreviewCaps
	}{
		{"without a bytes window rows stay whole", 0, ledger.PreviewCaps{}},
		{"with a bytes window rows are previewed", 5000, pageCaps()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed, led, _ := NewFeed(SeqRows(1, 9))
			led.StubbedWindow = 6

			out, err := feed.Subscribe(t.Context(), "t1", -1, tc.windowBytes)
			require.NoError(t, err)
			frames := Take(t, out, 4)

			assert.Equal(t, []int64{7, 8, 9}, SeqsOf(frames))
			assert.Equal(t, []int64{6, 0, 0}, []int64{frames[0].From, frames[1].From, frames[2].From})
			assert.Equal(t, frame.Frame{Type: frame.Ready, Seq: 9}, frames[3])
			assert.Equal(t, []frame.WindowSpec{{Rows: 1, Bytes: tc.windowBytes, Upto: 9, Preview: tc.wantCap}}, led.Specs)
		})
	}
}

func pageCaps() ledger.PreviewCaps {
	return ledger.PreviewCaps{Detail: 8 << 10, Message: 64 << 10}
}

func rowAt[B any](
	t *testing.T,
	seq int64,
	kind ledger.Kind,
	body B,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(kind, "T1", "", body)
	require.NoError(t, err)
	row.ChatID, row.Seq = "t1", seq
	return row
}

func TestRegression_FeedAppendedCutsARowLikeTheWindowDoes(t *testing.T) {
	long := strings.Repeat("line\n", 300_000)
	cases := []struct {
		name string
		kind ledger.Kind
		body any
	}{
		{"a tool's output", ledger.KindToolCall, session.ToolCall{ToolID: "a", Phase: session.ToolPost, Output: long}},
		{"a message", ledgerrow.KindAssistantText, message.AssistantText{MessageID: "m", Text: long}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := rowAt(t, 1, tc.kind, tc.body)
			feed, _, _ := NewFeed(nil)
			out, err := feed.Subscribe(t.Context(), "t1", 0, 5000)
			require.NoError(t, err)
			Take(t, out, 1)

			feed.Appended("t1", []ledger.Row{row})
			live := Take(t, out, 1)[0].Row

			reopened, _, _ := NewFeed([]ledger.Row{row})
			window, err := reopened.Subscribe(t.Context(), "t1", 0, 5000)
			require.NoError(t, err)
			read := Take(t, window, 1)[0].Row
			assert.NotEmpty(t, live.Trimmed, "its full text is offered")
			assert.Equal(t, read.Trimmed, live.Trimmed)
			assert.JSONEq(t, string(read.Body), string(live.Body))
		})
	}
}

func TestFeedSubscribeSinceBeyondTheHeadResyncsFromTheHead(t *testing.T) {
	feed, _, _ := NewFeed(SeqRows(1, 2))

	out, err := feed.Subscribe(t.Context(), "t1", 5, 0)

	require.NoError(t, err)
	assert.Equal(t, []frame.Frame{{Type: frame.Resync, Seq: 2}}, Drain(out))
}

func TestFeedSubscribeUnknownThreadIsNotFound(t *testing.T) {
	feed, _, _ := NewFeed(nil)

	_, err := feed.Subscribe(t.Context(), "nope", 0, 0)

	require.ErrorIs(t, err, frame.ErrThreadNotFound)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestFeedSubscribeThreadPresenceErrorIsReturned(t *testing.T) {
	feed, _, threads := NewFeed(nil)
	threads.Err = errors.New("store down")

	_, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.ErrorIs(t, err, threads.Err)
}

func TestFeedSubscribeLedgerHeadErrorFailsTheFeed(t *testing.T) {
	feed, led, _ := NewFeed(nil)
	led.StateEr = errors.New("head gone")

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []frame.Frame{{Type: frame.Failed}}, Drain(out))
}

func TestFeedAnnounceDeliversTheThreadsLiveStateToItsSubscribers(t *testing.T) {
	feed, _, _ := NewFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-out
	other, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-other
	live := snapshot.Thread{Record: record.Record{ID: "t1"}, Phase: model.PhaseLive, Version: 3}

	feed.Announce(snapshot.Announcement{Thread: live})
	feed.Announce(snapshot.Announcement{Thread: snapshot.Thread{Record: record.Record{ID: "t1"}}, Deleted: true})

	assert.Equal(t, frame.Frame{Type: frame.Live, Live: &live}, <-out)
	assert.Equal(t, frame.Frame{Type: frame.Live, Live: &live}, <-other)
}
