package chatlog

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog/fold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const turnsPage = 512

type turnsReader struct {
	ledger port.LedgerReader
}

func NewReadTurns(
	ledger port.LedgerReader,
) ReadTurns {
	return &turnsReader{ledger: ledger}
}

func (r *turnsReader) Turns(
	ctx context.Context,
	threadID string,
) (
	[]chat.LedgerTurn,
	error,
) {
	f := fold.New()
	for after := int64(0); ; {
		rows, err := r.ledger.Read(ctx, threadID, after, turnsPage)
		if err != nil {
			return nil, fmt.Errorf("transcript: turns: %w", err)
		}
		for _, row := range rows {
			f.Apply(row)
		}
		if len(rows) < turnsPage {
			return f.Said(), nil
		}
		after = rows[len(rows)-1].Seq
	}
}
