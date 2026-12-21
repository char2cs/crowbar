package ledgerlock

import (
	"context"
	"fmt"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type LockWriter interface {
	Do(
		ctx context.Context,
		chatID string,
		decide func(modelledger.State) ([]modelledger.Row, error),
	) (
		[]modelledger.Row,
		error,
	)
}

type lockWriter struct {
	ledger port.Ledger
	locks  Locker
}

func NewLockWriter(
	store port.Ledger,
	locks Locker,
) LockWriter {
	return lockWriter{ledger: store, locks: locks}
}

func (w lockWriter) Do(
	ctx context.Context,
	chatID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	rows []modelledger.Row,
	err error,
) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("transcript: write chat %s: %w", chatID, err)
	}
	unlock, err := w.locks.Lock(ctx, chatID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	rows, _, err = w.ledger.Do(ctx, chatID, decide)
	if err != nil {
		return nil, fmt.Errorf("transcript: write chat %s: %w", chatID, err)
	}
	return rows, nil
}
