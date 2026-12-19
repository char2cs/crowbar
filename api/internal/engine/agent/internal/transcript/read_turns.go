package transcript

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const turnsPage = 512

type ReadTurns struct {
	ledger port.LedgerReader
}

func NewReadTurns(
	ledger port.LedgerReader,
) *ReadTurns {
	return &ReadTurns{ledger: ledger}
}

func (r *ReadTurns) Turns(
	ctx context.Context,
	threadID string,
) (
	[]chat.LedgerTurn,
	error,
) {
	f := newTurnFold()
	for after := int64(0); ; {
		rows, err := r.ledger.Read(ctx, threadID, after, turnsPage)
		if err != nil {
			return nil, fmt.Errorf("transcript: turns: %w", err)
		}
		for _, row := range rows {
			f.apply(row)
		}
		if len(rows) < turnsPage {
			return f.said(), nil
		}
		after = rows[len(rows)-1].Seq
	}
}
