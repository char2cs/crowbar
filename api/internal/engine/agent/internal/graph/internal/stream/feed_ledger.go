package stream

import (
	"context"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	windowport "github.com/char2cs/crowbar/api/internal/engine/agent/port/window"
)

type feedLedger struct {
	ledger ledgerport.Ledger
	reader ledgerport.Reader
	window windowport.Trimmer
}

func (f feedLedger) State(
	ctx context.Context,
	threadID string,
) (
	modelledger.State,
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
	[]modelledger.Row,
	error,
) {
	return f.reader.Read(ctx, threadID, afterSeq, limit)
}

func (f feedLedger) Window(
	ctx context.Context,
	threadID string,
	spec modelledger.WindowSpec,
) (
	after int64,
	err error,
) {
	return f.window.Window(ctx, threadID, spec)
}

func (f feedLedger) Earlier(
	ctx context.Context,
	threadID string,
	turnIDs []string,
	upto int64,
	limit int,
) (
	[]modelledger.Row,
	error,
) {
	return f.window.Earlier(ctx, threadID, turnIDs, upto, limit)
}
