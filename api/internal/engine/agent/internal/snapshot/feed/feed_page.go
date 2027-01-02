package feed

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func (f *feed) firstPage(
	ctx context.Context,
	threadID string,
	since int64,
	windowBytes int64,
	st ledger.State,
) (
	page frame.RowsPage,
	err error,
) {
	head := st.Head()
	spec := frame.WindowSpec{Rows: max(-since, 0), Bytes: windowBytes, Upto: head, Preview: capsOf(windowBytes)}
	if since == head || head == 0 {
		return frame.RowsPage{}, nil
	}
	if since >= 0 && windowBytes <= 0 {
		rows, err := f.read(ctx, threadID, since, spec)
		return frame.RowsPage{Rows: rows}, err
	}
	from, err := f.ledger.Window(ctx, threadID, spec)
	if err != nil {
		return frame.RowsPage{}, fmt.Errorf("feed: %s: %w", threadID, err)
	}
	if since >= from {
		rows, err := f.read(ctx, threadID, since, spec)
		return frame.RowsPage{Rows: rows}, err
	}
	return f.page(ctx, threadID, from, spec, st.OpenTrail())
}

func (f *feed) page(
	ctx context.Context,
	threadID string,
	from int64,
	spec frame.WindowSpec,
	trail *ledger.Trail,
) (
	page frame.RowsPage,
	err error,
) {
	rows, err := f.read(ctx, threadID, from, spec)
	if err != nil {
		return frame.RowsPage{}, err
	}
	if from == 0 {
		return frame.RowsPage{Rows: rows}, nil
	}
	for _, row := range slices.Backward(rows) {
		trail.Follow(row)
	}
	back := &walk{trail: trail, run: ledger.RunBefore(rows), budget: spec.Bytes, caps: spec.Preview}
	if err := f.walkBack(ctx, threadID, from, back); err != nil {
		return frame.RowsPage{}, err
	}
	return frame.RowsPage{Rows: append(back.carried(), rows...), From: from, Earlier: back.run.Earlier()}, nil
}

func (f *feed) walkBack(
	ctx context.Context,
	threadID string,
	from int64,
	back *walk,
) error {
	upto := from
	for upto > 0 && back.goesOn() {
		earlier, err := f.ledger.Earlier(ctx, threadID, back.trail.Turns(), upto, replayPage)
		if err != nil {
			return fmt.Errorf("feed: %s: carried: %w", threadID, err)
		}
		if len(earlier) == 0 {
			return nil
		}
		back.take(earlier)
		upto = earlier[len(earlier)-1].Seq - 1
	}
	return nil
}

func (f *feed) read(
	ctx context.Context,
	threadID string,
	after int64,
	spec frame.WindowSpec,
) (
	all []ledger.Row,
	err error,
) {
	all = []ledger.Row{}
	for after < spec.Upto {
		rows, err := f.ledger.Read(ctx, threadID, after, int(min(spec.Upto-after, replayPage)))
		if err != nil {
			return nil, fmt.Errorf("feed: %s: replay: %w", threadID, err)
		}
		if len(rows) == 0 {
			return all, nil
		}
		all = append(all, previewed(rows, spec.Preview)...)
		after = rows[len(rows)-1].Seq
	}
	return all, nil
}

func previewed(
	rows []ledger.Row,
	caps ledger.PreviewCaps,
) (
	out []ledger.Row,
) {
	out = make([]ledger.Row, 0, len(rows))
	for _, row := range rows {
		out = append(out, ledger.Preview(row, caps))
	}
	return out
}

func capsOf(
	windowBytes int64,
) ledger.PreviewCaps {
	if windowBytes <= 0 {
		return ledger.PreviewCaps{}
	}
	return previewCaps()
}

func previewCaps() ledger.PreviewCaps {
	return ledger.PreviewCaps{Detail: ledger.DetailPreview, Message: ledger.MessagePreview}
}
