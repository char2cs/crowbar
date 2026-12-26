package store

import (
	"context"
	"fmt"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func (s Settings) Remove(
	ctx context.Context,
	key domainsetting.Key,
) error {
	return s.rows.Atomically(ctx, func(tx adapterstore.Tx[row, string]) error {
		return removeRows(ctx, tx, key)
	})
}

func removeRows(
	ctx context.Context,
	tx adapterstore.Tx[row, string],
	key domainsetting.Key,
) error {
	all, err := tx.FindAll(ctx)
	if err != nil {
		return fmt.Errorf("repository/setting: remove: find: %w", err)
	}
	for _, r := range all {
		if r.Key != key.String() {
			continue
		}
		if err := tx.Delete(ctx, r.ID); err != nil {
			return fmt.Errorf("repository/setting: remove: delete: %w", err)
		}
	}
	return nil
}
