package feed

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/view"
)

type feedService struct {
	pages Pages
}

func (s *feedService) Subscribe(
	ctx context.Context,
	id string,
	since int64,
	windowBytes int64,
) (
	frames <-chan model.FeedFrameView,
	err error,
) {
	if err = argument.RequireThread(id); err != nil {
		return nil, fmt.Errorf("thread: feed: %w", err)
	}
	source, err := s.pages.Subscribe(ctx, id, since, windowBytes)
	if err != nil {
		return nil, fmt.Errorf("thread: feed %s: %w", id, err)
	}
	return view.FeedFrameViews(ctx, source), nil
}

func (s *feedService) Rows(
	ctx context.Context,
	id string,
	before int64,
	bytes int64,
) (
	page model.FeedRowsPageView,
	err error,
) {
	if err = argument.RequireThread(id); err != nil {
		return model.FeedRowsPageView{}, fmt.Errorf("thread: rows: %w", err)
	}
	source, err := s.pages.Rows(ctx, id, before, bytes)
	if err != nil {
		return model.FeedRowsPageView{}, fmt.Errorf("thread: rows %s: %w", id, err)
	}
	return view.FeedRowsPageView(source), nil
}

func (s *feedService) Row(
	ctx context.Context,
	id string,
	seq int64,
) (
	row ledger.Row,
	err error,
) {
	if err = argument.RequireThread(id); err != nil {
		return ledger.Row{}, fmt.Errorf("thread: row: %w", err)
	}
	row, err = s.pages.Row(ctx, id, seq)
	if err != nil {
		return ledger.Row{}, fmt.Errorf("thread: row %d of %s: %w", seq, id, err)
	}
	return row, nil
}
