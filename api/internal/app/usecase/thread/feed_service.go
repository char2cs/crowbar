package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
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
	frames <-chan agent.Frame,
	err error,
) {
	if err = requireThread(id); err != nil {
		return nil, fmt.Errorf("thread: feed: %w", err)
	}
	frames, err = s.pages.Subscribe(ctx, id, since, windowBytes)
	if err != nil {
		return nil, fmt.Errorf("thread: feed %s: %w", id, err)
	}
	return frames, nil
}

func (s *feedService) Rows(
	ctx context.Context,
	id string,
	before int64,
	bytes int64,
) (
	page agent.RowsPage,
	err error,
) {
	if err = requireThread(id); err != nil {
		return agent.RowsPage{}, fmt.Errorf("thread: rows: %w", err)
	}
	page, err = s.pages.Rows(ctx, id, before, bytes)
	if err != nil {
		return agent.RowsPage{}, fmt.Errorf("thread: rows %s: %w", id, err)
	}
	return page, nil
}

func (s *feedService) Row(
	ctx context.Context,
	id string,
	seq int64,
) (
	row ledger.Row,
	err error,
) {
	if err = requireThread(id); err != nil {
		return ledger.Row{}, fmt.Errorf("thread: row: %w", err)
	}
	row, err = s.pages.Row(ctx, id, seq)
	if err != nil {
		return ledger.Row{}, fmt.Errorf("thread: row %d of %s: %w", seq, id, err)
	}
	return row, nil
}
