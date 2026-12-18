package feed

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/hub"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	previewBytes     = 8 << 10
	DefaultPageBytes = 256 << 10
	MaxPageBytes     = 4 << 20
	feedCapacity     = 1024
	replayPage       = 512
)

type Feed interface {
	Subscribe(
		ctx context.Context,
		threadID string,
		since int64,
		windowBytes int64,
	) (
		<-chan frame.Frame,
		error,
	)
	Appended(
		threadID string,
		rows []ledger.Row,
	)
	Delta(
		threadID string,
		delta ledger.FeedDelta,
	)
	Announce(
		announcement state.Announcement,
	)
	Gone(
		threadID string,
	)
	Blob(
		ctx context.Context,
		threadID string,
		ref string,
	) (
		[]byte,
		error,
	)
	Rows(
		ctx context.Context,
		threadID string,
		before int64,
		bytes int64,
	) (
		page frame.RowsPage,
		err error,
	)
	Row(
		ctx context.Context,
		threadID string,
		seq int64,
	) (
		ledger.Row,
		error,
	)
}

type feed struct {
	threads port.ThreadPresence
	ledger  frame.FeedLedger
	blobs   Blobs
	drafts  Drafts
	hub     hub.FeedHub
}

func NewFeed(
	threads port.ThreadPresence,
	ledger frame.FeedLedger,
	blobs Blobs,
	drafts Drafts,
) Feed {
	return &feed{
		threads: threads,
		ledger:  ledger,
		blobs:   blobs,
		drafts:  drafts,
		hub:     hub.NewFeedHub(feedCapacity),
	}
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
	return f.hub.Open(ctx, threadID, since, func(emit func(frame.Frame) bool) error {
		return f.attach(ctx, threadID, since, windowBytes, emit)
	}), nil
}

func (f *feed) Appended(
	threadID string,
	rows []ledger.Row,
) {
	f.hub.Rows(threadID, rows)
}

func (f *feed) Delta(
	threadID string,
	delta ledger.FeedDelta,
) {
	f.hub.Delta(threadID, delta)
}

func (f *feed) Announce(
	announcement state.Announcement,
) {
	if announcement.Deleted {
		return
	}
	f.hub.Live(announcement.Thread.Record.ID, announcement.Thread)
}

func (f *feed) Gone(
	threadID string,
) {
	f.hub.Deleted(threadID)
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
		return hub.ErrEnded
	}
	st, err := f.ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("feed: %s: head: %w", threadID, err)
	}
	head := st.Head()
	if since > head {
		emit(frame.Frame{Type: frame.Resync, Seq: head})
		return hub.ErrEnded
	}
	after, from, err := f.openWindow(ctx, threadID, since, windowBytes, st)
	if err != nil {
		return err
	}
	err = f.replay(ctx, threadID, after, head, previewLimitOf(windowBytes), func(row ledger.Row) bool {
		frame := hub.RowFrame(row)
		frame.From, from = from, 0
		return emit(frame)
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
	st ledger.State,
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
	st ledger.State,
	emit func(frame.Frame) bool,
) error {
	if !emit(frame.Frame{Type: frame.Ready, Seq: head}) {
		return ctx.Err()
	}
	for _, delta := range f.drafts.Snapshot(threadID, st) {
		if !emit(hub.DeltaFrame(delta)) {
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
	visit func(ledger.Row) bool,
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
	rows []ledger.Row,
	previewLimit int,
	visit func(ledger.Row) bool,
) bool {
	for _, row := range rows {
		if previewLimit > 0 {
			row = ledger.Preview(row, previewLimit)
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
	st ledger.State,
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
