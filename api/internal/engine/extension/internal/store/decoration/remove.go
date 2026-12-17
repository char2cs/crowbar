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
	return s.transact(ctx, func(
		session Session,
		announced *announcements,
	) error {
		entries, err := session.Scanner.Scan(ctx, scope)
		if err != nil {
			return fmt.Errorf("decoration: scan %v: %w", scope, err)
		}
		return removeBySpace(ctx, session, announced, groupBySpace(entries))
	})
}

func removeBySpace(
	ctx context.Context,
	session Session,
	announced *announcements,
	bySpace map[string][]Entry,
) error {
	for _, space := range slices.Sorted(maps.Keys(bySpace)) {
		if err := removeEntries(ctx, session, announced, space, bySpace[space]); err != nil {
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

func removeEntries(
	ctx context.Context,
	session Session,
	announced *announcements,
	space string,
	entries []Entry,
) error {
	revision, err := advanceRevision(ctx, session, space)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err = session.Entries.Delete(ctx, entry.Key); err != nil {
			return fmt.Errorf("decoration: delete %s: %w", entry.Key, err)
		}
	}
	announced.add(space, revision)
	return nil
}
