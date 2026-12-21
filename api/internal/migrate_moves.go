package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const migrateMovePrefix = "migrate-move-"

type migrateMoves struct {
	threads *agent.Threads
}

func (m migrateMoves) Move(
	ctx context.Context,
	thread thread.ID,
	target string,
) error {
	move := ledger.Move{RequestID: migrateMovePrefix + thread.String(), To: target}
	ready, err := m.threads.Move(ctx, thread.String(), move)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	if !ready {
		return nil
	}
	if err = m.threads.ApplyMove(ctx, thread.String(), move.RequestID, ""); err != nil {
		return fmt.Errorf("apply: %w", err)
	}
	return nil
}
