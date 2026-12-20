package feed_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ frame.FeedLedger = struct {
	port.Ledger
	port.LedgerReader
	port.LedgerWindow
}{}

func TestFeedSubscribeReplaysAfterSinceThenReadyThenLive(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(feedfix.SeqRows(1, 3))
	out, err := feed.Subscribe(t.Context(), "t1", 1, 0)
	require.NoError(t, err)

	frames := feedfix.Take(t, out, 3)
	feed.Appended("t1", feedfix.SeqRows(4, 4))
	frames = append(frames, feedfix.Take(t, out, 1)...)

	assert.Equal(t, []int64{2, 3, 4}, feedfix.SeqsOf(frames))
	assert.Equal(t, frame.Frame{Type: frame.Ready, Seq: 3}, frames[2])
}

func TestFeedSubscribeDraftsFollowReady(t *testing.T) {
	draft := session.FeedDelta{ID: "m1", Stream: "answer", N: 2, Text: "ab", Replace: true}
	feed, _, _ := feedfix.NewFeed(feedfix.SeqRows(1, 1), draft)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)

	frames := feedfix.Take(t, out, 3)

	assert.Equal(t, frame.Row, frames[0].Type)
	assert.Equal(t, frame.Ready, frames[1].Type)
	assert.Equal(t, frame.Frame{Type: frame.Delta, Delta: &draft}, frames[2])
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
			feed, led, _ := feedfix.NewFeed(feedfix.SeqRows(1, 9))
			led.StubbedWindow = 6

			out, err := feed.Subscribe(t.Context(), "t1", -1, tc.windowBytes)
			require.NoError(t, err)
			frames := feedfix.Take(t, out, 4)

			assert.Equal(t, []int64{7, 8, 9}, feedfix.SeqsOf(frames))
			assert.Equal(t, []int64{6, 0, 0}, []int64{frames[0].From, frames[1].From, frames[2].From})
			assert.Equal(t, frame.Frame{Type: frame.Ready, Seq: 9}, frames[3])
			assert.Equal(t, []frame.WindowSpec{{Rows: 1, Bytes: tc.windowBytes, PreviewCap: tc.wantCap}}, led.Specs)
		})
	}
}

func TestFeedSubscribeWindowKeepsTheTurnsOfOpenWork(t *testing.T) {
	turn, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", session.TurnStarted{RequestID: "T1"})
	require.NoError(t, err)
	turn.ChatID, turn.Seq = "t1", 1
	feed, led, _ := feedfix.NewFeed([]ledger.Row{turn})

	out, err := feed.Subscribe(t.Context(), "t1", -1, 0)
	require.NoError(t, err)
	feedfix.Take(t, out, 2)

	assert.Equal(t, [][]string{{"T1"}}, led.Keeps)
}

func TestFeedSubscribeSinceBeyondTheHeadResyncsFromTheHead(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(feedfix.SeqRows(1, 2))

	out, err := feed.Subscribe(t.Context(), "t1", 5, 0)

	require.NoError(t, err)
	assert.Equal(t, []frame.Frame{{Type: frame.Resync, Seq: 2}}, feedfix.Drain(out))
}

func TestFeedSubscribeUnknownThreadIsNotFound(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)

	_, err := feed.Subscribe(t.Context(), "nope", 0, 0)

	require.ErrorIs(t, err, frame.ErrThreadNotFound)
	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestFeedSubscribeThreadPresenceErrorIsReturned(t *testing.T) {
	feed, _, threads := feedfix.NewFeed(nil)
	threads.Err = errors.New("store down")

	_, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.ErrorIs(t, err, threads.Err)
}

func TestFeedSubscribeLedgerHeadErrorFailsTheFeed(t *testing.T) {
	feed, led, _ := feedfix.NewFeed(nil)
	led.StateEr = errors.New("head gone")

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []frame.Frame{{Type: frame.Failed}}, feedfix.Drain(out))
}

func TestFeedAnnounceDeliversTheThreadsLiveStateToItsSubscribers(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-out
	other, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-other
	live := state.Thread{Record: record.Record{ID: "t1"}, Phase: model.PhaseLive, Version: 3}

	feed.Announce(state.Announcement{Thread: live})
	feed.Announce(state.Announcement{Thread: state.Thread{Record: record.Record{ID: "t1"}}, Deleted: true})

	assert.Equal(t, frame.Frame{Type: frame.Live, Live: &live}, <-out)
	assert.Equal(t, frame.Frame{Type: frame.Live, Live: &live}, <-other)
}
