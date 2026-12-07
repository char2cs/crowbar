package decoration

import (
	"context"
	"fmt"
)

func (s *Store) Clear(
	ctx context.Context,
	key Key,
) error {
	if err := validateKey(key); err != nil {
		return fmt.Errorf("decoration: clear %s: %w", key, err)
	}
	return s.atomic.Atomically(ctx, func(session Session) error {
		return s.drop(ctx, session, key)
	})
}

func (s *Store) drop(
	ctx context.Context,
	session Session,
	key Key,
) error {
	existing, err := session.Entries.Find(ctx, key)
	if err != nil {
		return fmt.Errorf("decoration: find %s: %w", key, err)
	}
	if existing == nil {
		return nil
	}
	return s.removeEntries(ctx, session, key.Space, []Entry{*existing})
}
