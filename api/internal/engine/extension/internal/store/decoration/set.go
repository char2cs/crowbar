package decoration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (s *Store) Set(
	ctx context.Context,
	key Key,
	items []Item,
) error {
	if len(items) == 0 {
		return s.Clear(ctx, key)
	}
	payload, err := validate(key, items)
	if err != nil {
		return fmt.Errorf("decoration: set %s: %w", key, err)
	}
	return s.atomic.Atomically(ctx, func(session Session) error {
		return s.write(ctx, session, key, payload)
	})
}

func (s *Store) write(
	ctx context.Context,
	session Session,
	key Key,
	payload json.RawMessage,
) error {
	existing, err := session.Entries.Find(ctx, key)
	if err != nil {
		return fmt.Errorf("decoration: find %s: %w", key, err)
	}
	if existing != nil && bytes.Equal(existing.Items, payload) {
		return nil
	}
	if existing == nil {
		if err = admit(ctx, session, key); err != nil {
			return err
		}
	}
	revision, err := advanceRevision(ctx, session, key.Space)
	if err != nil {
		return err
	}
	entry := Entry{Key: key, Items: payload, Revision: revision}
	if err = session.Entries.Put(ctx, entry); err != nil {
		return fmt.Errorf("decoration: put %s: %w", key, err)
	}
	return s.announce(ctx, session, key.Space, Change{Revision: revision, Changed: []Entry{entry}})
}

func admit(
	ctx context.Context,
	session Session,
	key Key,
) error {
	class := key.Target.Kind.class()
	count, err := session.Counter.Count(ctx, key.Owner, class)
	if err != nil {
		return fmt.Errorf("decoration: count %s: %w", key.Owner, err)
	}
	if class.room(count) <= 0 {
		return fmt.Errorf("decoration: set %s: %w", key, model.ErrFull)
	}
	return nil
}
