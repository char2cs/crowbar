package writer

import (
	"context"
	"fmt"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const movePrefix = "migrate-move-"

type Moves struct {
	Threads *agent.Threads
}

func (m Moves) Move(
	ctx context.Context,
	subject thread.ID,
	target string,
) error {
	move := ledgermove.Move{RequestID: movePrefix + subject.String(), To: target}
	ready, err := m.Threads.Move(ctx, subject.String(), move)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	if !ready {
		return nil
	}
	if err = m.Threads.ApplyMove(ctx, subject.String(), move.RequestID, ""); err != nil {
		return fmt.Errorf("apply: %w", err)
	}
	return nil
}
