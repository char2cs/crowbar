package store

import (
	"context"
	"fmt"
	"slices"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func (t Tx) Prune(
	ctx context.Context,
	retained int,
) error {
	all, err := t.rows.FindAll(ctx)
	if err != nil {
		return fmt.Errorf("repository/operation: prune: %w", err)
	}
	settled := slices.DeleteFunc(all, isOpen)
	if len(settled) <= retained {
		return nil
	}
	slices.SortStableFunc(settled, newestFirst)
	for _, r := range settled[retained:] {
		if err := t.rows.Delete(ctx, r.ID); err != nil {
			return fmt.Errorf("repository/operation: prune %s: %w", r.ID, err)
		}
	}
	return nil
}

func isOpen(
	r row,
) bool {
	return domainoperation.State(r.State).Open()
}

func newestFirst(
	a row,
	b row,
) int {
	return b.UpdatedAt.Compare(a.UpdatedAt)
}
