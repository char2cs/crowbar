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
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	previewBytes     = 8 << 10
	DefaultPageBytes = 256 << 10
	MaxPageBytes     = 4 << 20
	feedCapacity     = 1024
	replayPage       = 512
)

type feed struct {
	threads port.ThreadPresence
	ledger  frame.FeedLedger
	blobs   Blobs
	drafts  Drafts
	opening subscription.Opening
	pushing subscription.Pushing
}

func NewFeed(
	threads port.ThreadPresence,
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
	f.pushing.Rows(threadID, rows)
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
	after, from, err := f.openWindow(ctx, threadID, since, windowBytes, st)
	if err != nil {
		return err
	}
	err = f.replay(ctx, threadID, after, head, previewLimitOf(windowBytes), func(row modelledger.Row) bool {
		rowFrame := subscription.RowFrame(row)
		rowFrame.From, from = from, 0
		return emit(rowFrame)
	})
	if err != nil {
		return err
	}
	return f.settle(ctx, threadID, head, st, emit)
}

func (f *feed) openWindow(
	ctx context.Context,
	threadID string,
	since int64,
	windowBytes int64,
	st modelledger.State,
) (
	after int64,
	from int64,
	err error,
) {
	if since >= 0 {
		return since, 0, nil
	}
	spec := frame.WindowSpec{Rows: -since, Bytes: windowBytes, PreviewCap: previewCapOf(windowBytes)}
	after, err = f.ledger.Window(ctx, threadID, spec, openTurns(st))
	if err != nil {
		return 0, 0, fmt.Errorf("feed: %s: %w", threadID, err)
	}
	return after, after, nil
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

func (f *feed) replay(
	ctx context.Context,
	threadID string,
	after int64,
	upto int64,
	previewLimit int,
	visit func(modelledger.Row) bool,
) error {
	for after < upto {
		rows, err := f.ledger.Read(ctx, threadID, after, int(min(upto-after, replayPage)))
		if err != nil {
			return fmt.Errorf("feed: %s: replay: %w", threadID, err)
		}
		if len(rows) == 0 {
			return nil
		}
		if !visitAll(rows, previewLimit, visit) {
			return ctx.Err()
		}
		after = rows[len(rows)-1].Seq
	}
	return nil
}

func visitAll(
	rows []modelledger.Row,
	previewLimit int,
	visit func(modelledger.Row) bool,
) bool {
	for _, row := range rows {
		if previewLimit > 0 {
			row = modelledger.Preview(row, previewLimit)
		}
		if !visit(row) {
			return false
		}
	}
	return true
}

func previewCapOf(
	windowBytes int64,
) int64 {
	if windowBytes > 0 {
		return previewBytes
	}
	return 0
}

func previewLimitOf(
	windowBytes int64,
) int {
	return int(previewCapOf(windowBytes))
}

func openTurns(
	st modelledger.State,
) (
	ids []string,
) {
	if turn, ok := st.RunningTurn(); ok {
		ids = append(ids, turn.ID)
	}
	for _, ask := range st.PendingAsks() {
		ids = append(ids, ask.TurnID)
	}
	for _, agent := range st.Subagents() {
		ids = append(ids, agent.TurnID)
	}
	for _, prompt := range st.PendingPrompts() {
		ids = append(ids, prompt.TurnID)
	}
	for _, id := range st.LiveShells() {
		shell, _ := st.ShellOf(id)
		ids = append(ids, shell.TurnID)
	}
	return ids
}
