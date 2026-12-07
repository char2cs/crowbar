package decoration

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

func (s *Store) removeScope(
	ctx context.Context,
	scope Scope,
) error {
	return s.atomic.Atomically(ctx, func(session Session) error {
		entries, err := session.Scanner.Scan(ctx, scope)
		if err != nil {
			return fmt.Errorf("decoration: scan %v: %w", scope, err)
		}
		return s.removeBySpace(ctx, session, groupBySpace(entries))
	})
}

func (s *Store) removeBySpace(
	ctx context.Context,
	session Session,
	bySpace map[string][]Entry,
) error {
	for _, space := range slices.Sorted(maps.Keys(bySpace)) {
		if err := s.removeEntries(ctx, session, space, bySpace[space]); err != nil {
			return err
		}
	}
	return nil
}

func groupBySpace(
	entries []Entry,
) (
	bySpace map[string][]Entry,
) {
	bySpace = map[string][]Entry{}
	for _, entry := range entries {
		bySpace[entry.Key.Space] = append(bySpace[entry.Key.Space], entry)
	}
	return bySpace
}

func (s *Store) removeEntries(
	ctx context.Context,
	session Session,
	space string,
	entries []Entry,
) error {
	revision, err := advanceRevision(ctx, session, space)
	if err != nil {
		return err
	}
	removed := make([]Key, 0, len(entries))
	for _, entry := range entries {
		if err = session.Entries.Delete(ctx, entry.Key); err != nil {
			return fmt.Errorf("decoration: delete %s: %w", entry.Key, err)
		}
		removed = append(removed, entry.Key)
	}
	return s.announce(ctx, session, space, Change{Revision: revision, Removed: removed})
}
