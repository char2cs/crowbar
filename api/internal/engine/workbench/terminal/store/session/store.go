package session

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store"
)

type Store struct {
	rows  store.AtomicRows[Row]
	clock func() time.Time
}

func NewStore(
	rows store.AtomicRows[Row],
	clock func() time.Time,
) *Store {
	return &Store{rows: rows, clock: clock}
}

func (s *Store) Save(
	ctx context.Context,
	session Row,
) error {
	err := s.rows.Atomically(ctx, func(tx store.Tx[Row]) error {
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

func (s *Store) Delete(
	ctx context.Context,
	id string,
) error {
	if err := s.rows.Delete(ctx, id); err != nil {
		return fmt.Errorf("terminal: delete session %s: %w", id, err)
	}
	return nil
}

func (s *Store) List(
	ctx context.Context,
) (
	sessions []Row,
	err error,
) {
	sessions, err = s.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminal: list sessions: %w", err)
	}
	return sessions, nil
}
