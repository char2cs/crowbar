package feed

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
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
	carried, err := f.carried(ctx, threadID, from, spec, trail)
	if err != nil {
		return frame.RowsPage{}, err
	}
	return frame.RowsPage{Rows: append(carried, rows...), From: from}, nil
}

func (f *feed) carried(
	ctx context.Context,
	threadID string,
	from int64,
	spec frame.WindowSpec,
	trail *ledger.Trail,
) (
	rows []ledger.Row,
	err error,
) {
	rows = []ledger.Row{}
	budget := spec.Bytes
	upto := from
	for upto > 0 && !trail.Complete() {
		earlier, err := f.ledger.Earlier(ctx, threadID, trail.Turns(), upto, replayPage)
		if err != nil {
			return nil, fmt.Errorf("feed: %s: carried: %w", threadID, err)
		}
		if len(earlier) == 0 {
			break
		}
		found := previewed(wanted(earlier, trail), spec.Preview)
		kept := affordable(found, budget)
		for _, row := range kept {
			budget -= int64(len(row.Body))
		}
		slices.Reverse(kept)
		rows = append(kept, rows...)
		if len(kept) < len(found) {
			return rows, nil
		}
		upto = earlier[len(earlier)-1].Seq - 1
	}
	return rows, nil
}

func affordable(
	rows []ledger.Row,
	budget int64,
) []ledger.Row {
	for i, row := range rows {
		budget -= int64(len(row.Body))
		if budget < 0 {
			return rows[:i]
		}
	}
	return rows
}

func wanted(
	earlier []ledger.Row,
	trail *ledger.Trail,
) (
	rows []ledger.Row,
) {
	for _, row := range earlier {
		if !trail.Wants(row) {
			continue
		}
		trail.Follow(row)
		rows = append(rows, row)
	}
	return rows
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
	return ledger.PreviewCaps{Detail: row.DetailPreview, Message: row.MessagePreview}
}
