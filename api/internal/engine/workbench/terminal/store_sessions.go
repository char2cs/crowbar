package terminal

import (
	"context"
	"fmt"
	"time"
)

type StoreSessions struct {
	rows  StoreAtomicRows[StoreSession]
	clock func() time.Time
}

func NewStoreSessions(
	rows StoreAtomicRows[StoreSession],
	clock func() time.Time,
) *StoreSessions {
	return &StoreSessions{rows: rows, clock: clock}
}

func (s *StoreSessions) Save(
	ctx context.Context,
	session StoreSession,
) error {
	err := s.rows.Atomically(ctx, func(tx StoreTx[StoreSession]) error {
		existing, err := tx.FindByKey(ctx, session.ID)
		if err != nil {
			return fmt.Errorf("lookup: %w", err)
		}
		session.CreatedAt = s.clock().UTC()
		if existing != nil {
			session.CreatedAt = existing.CreatedAt
		}
		return tx.Save(ctx, session)
	})
	if err != nil {
		return fmt.Errorf("terminal: save session %s: %w", session.ID, err)
	}
	return nil
}

func (s *StoreSessions) Delete(
	ctx context.Context,
	id string,
) error {
	if err := s.rows.Delete(ctx, id); err != nil {
		return fmt.Errorf("terminal: delete session %s: %w", id, err)
	}
	return nil
}

func (s *StoreSessions) List(
	ctx context.Context,
) (
	sessions []StoreSession,
	err error,
) {
	sessions, err = s.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminal: list sessions: %w", err)
	}
	return sessions, nil
}
