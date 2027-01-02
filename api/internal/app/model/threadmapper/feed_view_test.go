package threadmapper_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/feedview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func feedOf(
	frames ...agent.Frame,
) (
	feed <-chan agent.Frame,
) {
	buffered := make(chan agent.Frame, len(frames))
	for _, frame := range frames {
		buffered <- frame
	}
	close(buffered)
	return buffered
}

func TestFeedFrameViewsMapsEveryFrame(t *testing.T) {
	t.Parallel()

	row := ledgerrow.Row{ChatID: "t1", Seq: 4}
	delta := ledger.Delta{ID: "m1", N: 1, Text: "he"}
	earlier := work.Earlier{Steps: 9}
	feed := feedOf(
		agent.Frame{Type: "row", Row: &row, From: 2, Earlier: &earlier},
		agent.Frame{Type: "delta", Delta: &delta},
		agent.Frame{Type: "ready", Seq: 4},
	)

	var got []feedview.Frame
	for frame := range threadmapper.FeedFrameViews(t.Context(), feed) {
		got = append(got, frame)
	}

	assert.Equal(t, []feedview.Frame{
		{Type: "row", Row: &row, From: 2, Earlier: &earlier},
		{Type: "delta", Delta: &delta},
		{Type: "ready", Seq: 4},
	}, got)
}

func TestFeedFrameViewsCarriesTheLiveStateOfTheThread(t *testing.T) {
	t.Parallel()

	live := agent.ThreadSnapshot{Record: agent.Thread{ID: "t1", SpaceID: "s1"}, Phase: "live", Version: 5}

	got := <-threadmapper.FeedFrameViews(t.Context(), feedOf(agent.Frame{Type: "live", Live: &live}))

	require.NotNil(t, got.Live)
	assert.Equal(t, "live", got.Type)
	assert.Equal(t, "live", got.Live.Phase)
	assert.Equal(t, int64(5), got.Live.Version)
}

func TestFeedFrameViewsClosesWhenTheContextEnds(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	views := threadmapper.FeedFrameViews(ctx, feedOf(agent.Frame{Type: "ready"}, agent.Frame{Type: "ready"}))

	for range views {
	}
}

func TestFeedRowsPageViewMapsThePage(t *testing.T) {
	t.Parallel()

	rows := []ledgerrow.Row{{ChatID: "t1", Seq: 3}}

	page := threadmapper.FeedRowsPageView(agent.RowsPage{Rows: rows, From: 3})

	assert.Equal(t, feedview.RowsPage{Rows: rows, From: 3}, page)
}
