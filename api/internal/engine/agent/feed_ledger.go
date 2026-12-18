package agent

import (
	"context"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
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
	transcript.AliasLedgerState,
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
	[]transcript.AliasLedgerRow,
	error,
) {
	return f.reader.Read(ctx, threadID, afterSeq, limit)
}

func (f feedLedger) Window(
	ctx context.Context,
	threadID string,
	spec modelledger.WindowSpec,
	keep []string,
) (
	after int64,
	err error,
) {
	return f.window.Window(ctx, threadID, spec, keep)
}
