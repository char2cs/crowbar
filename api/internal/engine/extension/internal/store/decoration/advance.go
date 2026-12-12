package decoration

import (
	"context"
	"fmt"
)

func advanceRevision(
	ctx context.Context,
	session Session,
	space string,
) (
	uint64,
	error,
) {
	if err := session.Revisions.Bump(ctx, space); err != nil {
		return 0, fmt.Errorf("decoration: bump revision %s: %w", space, err)
	}
	revision, err := session.Revisions.Current(ctx, space)
	if err != nil {
		return 0, fmt.Errorf("decoration: read revision %s: %w", space, err)
	}
	return revision, nil
}

func (s *Store) Advance(
	ctx context.Context,
	space string,
) (
	revision uint64,
	err error,
) {
	err = s.atomic.Atomically(ctx, func(session Session) error {
		revision, err = advanceRevision(ctx, session, space)
		return err
	})
	return revision, err
}
