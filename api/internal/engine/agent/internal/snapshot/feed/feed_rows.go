package feed

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (f *Feed) Rows(
	ctx context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	page frame.RowsPage,
	err error,
) {
	if before < 1 {
		return frame.RowsPage{}, fmt.Errorf("rows: before %d: %w", before, transcript.ErrProblemInvalidArgument)
	}
	if err := f.known(ctx, "rows", threadID); err != nil {
		return frame.RowsPage{}, err
	}
	bytes = min(max(bytes, 1), MaxPageBytes)
	spec := frame.WindowSpec{Bytes: bytes, Upto: before, PreviewCap: previewBytes}
	from, err := f.ledger.Window(ctx, threadID, spec, nil)
	if err != nil {
		return frame.RowsPage{}, fmt.Errorf("rows: %s: %w", threadID, err)
	}
	page = frame.RowsPage{Rows: []transcript.AliasLedgerRow{}, From: from}
	err = f.replay(ctx, threadID, from, before, previewBytes, func(row transcript.AliasLedgerRow) bool {
		page.Rows = append(page.Rows, row)
		return true
	})
	return page, err
}

func (f *Feed) Row(
	ctx context.Context,
	threadID string,
	seq int64,
) (
	transcript.AliasLedgerRow,
	error,
) {
	if err := f.known(ctx, "row", threadID); err != nil {
		return transcript.AliasLedgerRow{}, err
	}
	rows, err := f.ledger.Read(ctx, threadID, seq-1, 1)
	if err != nil {
		return transcript.AliasLedgerRow{}, fmt.Errorf("row: %s: %w", threadID, err)
	}
	missing := len(rows) == 0 || rows[0].Seq != seq
	if seq < 1 || missing {
		return transcript.AliasLedgerRow{}, fmt.Errorf("row: %s: seq %d: %w", threadID, seq, transcript.ErrProblemNotFound)
	}
	return rows[0], nil
}
