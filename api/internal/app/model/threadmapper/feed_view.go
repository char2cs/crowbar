package threadmapper

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func feedFrameView(
	frame agent.Frame,
) (
	view model.FeedFrameView,
) {
	view = model.FeedFrameView{
		Type:  string(frame.Type),
		Row:   frame.Row,
		Seq:   frame.Seq,
		From:  frame.From,
		Delta: frame.Delta,
	}
	if frame.Live != nil {
		live := SnapshotView(*frame.Live)
		view.Live = &live
	}
	return view
}

func FeedRowsPageView(
	page agent.RowsPage,
) model.FeedRowsPageView {
	return model.FeedRowsPageView{Rows: page.Rows, From: page.From}
}

func FeedFrameViews(
	ctx context.Context,
	frames <-chan agent.Frame,
) (
	views chan model.FeedFrameView,
) {
	views = make(chan model.FeedFrameView)
	go forwardFrames(ctx, frames, views)
	return views
}

func forwardFrames(
	ctx context.Context,
	frames <-chan agent.Frame,
	views chan<- model.FeedFrameView,
) {
	defer close(views)
	for frame := range frames {
		if !sendFrame(ctx, views, feedFrameView(frame)) {
			return
		}
	}
}

func sendFrame(
	ctx context.Context,
	views chan<- model.FeedFrameView,
	view model.FeedFrameView,
) bool {
	select {
	case views <- view:
		return true
	case <-ctx.Done():
		return false
	}
}
