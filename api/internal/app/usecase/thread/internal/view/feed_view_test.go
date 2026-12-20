package view_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFeedsSubscribeMapsEveryFrame(t *testing.T) {
	t.Parallel()

	row := ledger.Row{ChatID: "t1", Seq: 4}
	delta := ledger.FeedDelta{ID: "m1", N: 1, Text: "he"}
	usecase := spy.NewUsecase(&spy.Agent{Frames: []agent.Frame{
		{Type: "row", Row: &row, From: 2},
		{Type: "delta", Delta: &delta},
		{Type: "ready", Seq: 4},
	}}, &spy.Files{})

	frames, err := usecase.Feeds.Subscribe(t.Context(), "t1", 0, 64)

	require.NoError(t, err)
	var got []model.FeedFrameView
	for frame := range frames {
		got = append(got, frame)
	}
	assert.Equal(t, []model.FeedFrameView{
		{Type: "row", Row: &row, From: 2},
		{Type: "delta", Delta: &delta},
		{Type: "ready", Seq: 4},
	}, got)
}

func TestFeedsSubscribeCarriesTheLiveStateOfTheThread(t *testing.T) {
	t.Parallel()

	live := agent.ThreadSnapshot{Record: agent.Thread{ID: "t1", SpaceID: "s1"}, Phase: "live", Version: 5}
	usecase := spy.NewUsecase(&spy.Agent{Frames: []agent.Frame{{Type: "live", Live: &live}}}, &spy.Files{})

	frames, err := usecase.Feeds.Subscribe(t.Context(), "t1", 0, 64)

	require.NoError(t, err)
	got := <-frames
	require.NotNil(t, got.Live)
	assert.Equal(t, "live", got.Type)
	assert.Equal(t, "live", got.Live.Phase)
	assert.Equal(t, int64(5), got.Live.Version)
}

func TestFeedsSubscribeStopsWhenTheContextEnds(t *testing.T) {
	t.Parallel()

	usecase := spy.NewUsecase(&spy.Agent{Frames: []agent.Frame{{Type: "ready"}, {Type: "ready"}}}, &spy.Files{})
	ctx, cancel := context.WithCancel(t.Context())

	frames, err := usecase.Feeds.Subscribe(ctx, "t1", 0, 64)
	cancel()

	require.NoError(t, err)
	for range frames {
	}
}

func TestFeedsRowsMapsThePage(t *testing.T) {
	t.Parallel()

	rows := []ledger.Row{{ChatID: "t1", Seq: 3}}
	usecase := spy.NewUsecase(&spy.Agent{Page: agent.RowsPage{Rows: rows, From: 3}}, &spy.Files{})

	page, err := usecase.Feeds.Rows(t.Context(), "t1", 9, 128)

	require.NoError(t, err)
	assert.Equal(t, model.FeedRowsPageView{Rows: rows, From: 3}, page)
}
