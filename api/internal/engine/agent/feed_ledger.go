package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type feedLedger struct {
	ledger port.Ledger
	reader port.LedgerReader
	window port.LedgerWindow
}

func (f feedLedger) State(
	ctx context.Context,
	threadID string,
) (
	ledger.State,
	error,
) {
	return f.ledger.State(ctx, threadID)
}

func (f feedLedger) Read(
	ctx context.Context,
	threadID string,
	afterSeq int64,
	limit int,
) (
	[]ledger.Row,
	error,
) {
	return f.reader.Read(ctx, threadID, afterSeq, limit)
}

func (f feedLedger) Window(
	ctx context.Context,
	threadID string,
	spec model.WindowSpec,
	keep []string,
) (
	after int64,
	err error,
) {
	return f.window.Window(ctx, threadID, spec, keep)
}
