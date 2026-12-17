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
	return s.transact(ctx, func(
		session Session,
		announced *announcements,
	) error {
		return drop(ctx, session, announced, key)
	})
}

func drop(
	ctx context.Context,
	session Session,
	announced *announcements,
	key Key,
) error {
	existing, err := session.Entries.Find(ctx, key)
	if err != nil {
		return fmt.Errorf("decoration: find %s: %w", key, err)
	}
	if existing == nil {
		return nil
	}
	return removeEntries(ctx, session, announced, key.Space, []Entry{*existing})
}
