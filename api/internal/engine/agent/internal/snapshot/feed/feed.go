package feed

import (
	"context"
	"fmt"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/subscription"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

const (
	detailBytes      = 8 << 10
	messageBytes     = 64 << 10
	DefaultPageBytes = 256 << 10
	MaxPageBytes     = 4 << 20
	feedCapacity     = 1024
	liveBytes        = 256 << 10
	replayPage       = 256
)

type feed struct {
	threads thread.Presence
	ledger  frame.FeedLedger
	blobs   Blobs
	drafts  Drafts
	opening subscription.Opening
	pushing subscription.Pushing
}

func NewFeed(
	threads thread.Presence,
	ledger frame.FeedLedger,
	blobs Blobs,
	drafts Drafts,
) (
	streaming access.Streaming,
	reading access.Reading,
	publishing access.Publishing,
) {
	opening, pushing := subscription.NewFeedHub(feedCapacity)
	impl := &feed{
		threads: threads,
		ledger:  ledger,
		blobs:   blobs,
		drafts:  drafts,
		opening: opening,
		pushing: pushing,
	}
	return impl, impl, impl
}

func (f *feed) Subscribe(
	ctx context.Context,
	threadID string,
	since int64,
	windowBytes int64,
) (
	<-chan frame.Frame,
	error,
) {
	if err := f.known(ctx, "feed", threadID); err != nil {
		return nil, err
	}
	return f.opening.Open(ctx, threadID, since, func(emit func(frame.Frame) bool) error {
		return f.attach(ctx, threadID, since, windowBytes, emit)
	}), nil
}

func (f *feed) Appended(
	threadID string,
	rows []modelledger.Row,
) {
	f.pushing.Rows(threadID, previewed(rows, modelledger.PreviewCaps{Detail: liveBytes, Message: liveBytes}))
}

func (f *feed) Delta(
	threadID string,
	delta session.FeedDelta,
) {
	f.pushing.Delta(threadID, delta)
}

func (f *feed) Announce(
	announcement snapshot.Announcement,
) {
	if announcement.Deleted {
		return
	}
	f.pushing.Live(announcement.Thread.Record.ID, announcement.Thread)
}

func (f *feed) known(
	ctx context.Context,
	op string,
	threadID string,
) error {
	present, err := f.threads.Present(ctx, threadID)
	if err != nil {
		return fmt.Errorf("%s: %s: %w", op, threadID, err)
	}
	if !present {
		return fmt.Errorf("%s: %s: %w", op, threadID, frame.ErrThreadNotFound)
	}
	return nil
}

func (f *feed) attach(
	ctx context.Context,
	threadID string,
	since int64,
	windowBytes int64,
	emit func(frame.Frame) bool,
) error {
	present, err := f.threads.Present(ctx, threadID)
	if err != nil {
		return fmt.Errorf("feed: %s: %w", threadID, err)
	}
	if !present {
		emit(frame.Frame{Type: frame.Deleted})
		return subscription.ErrEnded
	}
	st, err := f.ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("feed: %s: head: %w", threadID, err)
	}
	head := st.Head()
	if since > head {
		emit(frame.Frame{Type: frame.Resync, Seq: head})
		return subscription.ErrEnded
	}
	page, err := f.firstPage(ctx, threadID, since, windowBytes, st)
	if err != nil {
		return err
	}
	for _, row := range page.Rows {
		rowFrame := subscription.RowFrame(row)
		rowFrame.From, page.From = page.From, 0
		rowFrame.Earlier, page.Earlier = page.Earlier, nil
		if !emit(rowFrame) {
			return ctx.Err()
		}
	}
	return f.settle(ctx, threadID, head, st, emit)
}

func (f *feed) settle(
	ctx context.Context,
	threadID string,
	head int64,
	st modelledger.State,
	emit func(frame.Frame) bool,
) error {
	if !emit(frame.Frame{Type: frame.Ready, Seq: head}) {
		return ctx.Err()
	}
	for _, delta := range f.drafts.Snapshot(threadID, st) {
		if !emit(subscription.DeltaFrame(delta)) {
			return ctx.Err()
		}
	}
	return nil
}
