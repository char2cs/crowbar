package decoration

import (
	"cmp"
	"context"
	"fmt"
	"slices"
)

func (s *Store) Snapshot(
	ctx context.Context,
	space string,
) (
	snapshot Snapshot,
	err error,
) {
	err = s.atomic.Atomically(ctx, func(session Session) error {
		entries, scanErr := session.Scanner.Scan(ctx, Scope{Space: space})
		if scanErr != nil {
			return fmt.Errorf("decoration: scan %s: %w", space, scanErr)
		}
		revision, revisionErr := session.Revisions.Current(ctx, space)
		if revisionErr != nil {
			return fmt.Errorf("decoration: read revision %s: %w", space, revisionErr)
		}
		slices.SortFunc(entries, compareEntries)
		snapshot = Snapshot{Revision: revision, Entries: entries}
		return nil
	})
	return snapshot, err
}

func compareEntries(
	left Entry,
	right Entry,
) int {
	return cmp.Compare(left.Key.String(), right.Key.String())
}
