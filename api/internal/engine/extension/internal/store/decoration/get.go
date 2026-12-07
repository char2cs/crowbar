package decoration

import (
	"context"
	"encoding/json"
	"fmt"
)

func (s *Store) Get(
	ctx context.Context,
	key Key,
) (
	items []Item,
	err error,
) {
	err = s.atomic.Atomically(ctx, func(session Session) error {
		entry, findErr := session.Entries.Find(ctx, key)
		if findErr != nil {
			return fmt.Errorf("decoration: find %s: %w", key, findErr)
		}
		if entry == nil {
			return nil
		}
		if decodeErr := json.Unmarshal(entry.Items, &items); decodeErr != nil {
			return fmt.Errorf("decoration: decode %s: %w", key, decodeErr)
		}
		return nil
	})
	return items, err
}
