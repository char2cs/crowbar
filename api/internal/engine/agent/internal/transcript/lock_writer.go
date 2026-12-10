package transcript

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type LockWriter struct {
	ledger port.Ledger
	locks  Locker
}

func NewLockWriter(
	store port.Ledger,
	locks Locker,
) LockWriter {
	return LockWriter{ledger: store, locks: locks}
}

func (w LockWriter) Do(
	ctx context.Context,
	chatID string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	rows []ledger.Row,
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
