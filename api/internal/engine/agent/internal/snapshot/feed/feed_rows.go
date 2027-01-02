package feed

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

func (f *feed) Rows(
	ctx context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	page frame.RowsPage,
	err error,
) {
	if before < 1 {
		return frame.RowsPage{}, fmt.Errorf("rows: before %d: %w", before, problem.ErrInvalidArgument)
	}
	if err := f.known(ctx, "rows", threadID); err != nil {
		return frame.RowsPage{}, err
	}
	bytes = min(max(bytes, 1), MaxPageBytes)
	spec := frame.WindowSpec{Bytes: bytes, Upto: before, Preview: capsOf(bytes)}
	from, err := f.ledger.Window(ctx, threadID, spec)
	if err != nil {
		return frame.RowsPage{}, fmt.Errorf("rows: %s: %w", threadID, err)
	}
	return f.page(ctx, threadID, from, spec, ledger.State{}.OpenTrail())
}

func (f *feed) Row(
	ctx context.Context,
	threadID string,
	seq int64,
) (
	ledger.Row,
	error,
) {
	if err := f.known(ctx, "row", threadID); err != nil {
		return ledger.Row{}, err
	}
	rows, err := f.ledger.Read(ctx, threadID, seq-1, 1)
	if err != nil {
		return ledger.Row{}, fmt.Errorf("row: %s: %w", threadID, err)
	}
	missing := len(rows) == 0 || rows[0].Seq != seq
	if seq < 1 || missing {
		return ledger.Row{}, fmt.Errorf("row: %s: seq %d: %w", threadID, seq, problem.ErrNotFound)
	}
	return rows[0], nil
}
