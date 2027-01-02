package threadmapper

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/feedview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func feedFrameView(
	frame agent.Frame,
) (
	view feedview.Frame,
) {
	view = feedview.Frame{
		Type:    string(frame.Type),
		Row:     frame.Row,
		Seq:     frame.Seq,
		From:    frame.From,
		Earlier: frame.Earlier,
		Delta:   frame.Delta,
	}
	if frame.Live != nil {
		live := SnapshotView(*frame.Live)
		view.Live = &live
	}
	return view
}

func FeedRowsPageView(
	page agent.RowsPage,
) feedview.RowsPage {
	return feedview.RowsPage{Rows: page.Rows, From: page.From, Earlier: page.Earlier}
}

func FeedFrameViews(
	ctx context.Context,
	frames <-chan agent.Frame,
) (
	views chan feedview.Frame,
) {
	views = make(chan feedview.Frame)
	go forwardFrames(ctx, frames, views)
	return views
}

func forwardFrames(
	ctx context.Context,
	frames <-chan agent.Frame,
	views chan<- feedview.Frame,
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
	views chan<- feedview.Frame,
	view feedview.Frame,
) bool {
	select {
	case views <- view:
		return true
	case <-ctx.Done():
		return false
	}
}
