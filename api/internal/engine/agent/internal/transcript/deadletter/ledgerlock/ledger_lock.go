package ledgerlock

import (
	"context"
	"fmt"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type ledgerLock struct {
	ledger ledgerport.Ledger
	locks  Locker
}

func NewLockWriter(
	store ledgerport.Ledger,
	locks Locker,
) LockWriter {
	return ledgerLock{ledger: store, locks: locks}
}

func (w ledgerLock) Do(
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
