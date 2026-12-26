package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func (s Settings) Put(
	ctx context.Context,
	value domainsetting.Value,
	fact []byte,
) error {
	return s.rows.Atomically(ctx, func(tx adapterstore.Tx[row, string]) error {
		return putRow(ctx, tx, value, fact)
	})
}

func putRow(
	ctx context.Context,
	tx adapterstore.Tx[row, string],
	value domainsetting.Value,
	fact []byte,
) error {
	found, err := tx.FindByKey(ctx, rowID(value.Key, value.Space))
	if err != nil {
		return fmt.Errorf("repository/setting: put: find: %w", err)
	}
	if found != nil && found.toValue() == value {
		return nil
	}
	if err := tx.Save(ctx, fromValue(value)); err != nil {
		return fmt.Errorf("repository/setting: put: save: %w", err)
	}
	if value.Reset {
		return nil
	}
	if err := outbox.Append(ctx, tx, fact); err != nil {
		return fmt.Errorf("repository/setting: put: %w", err)
	}
	return nil
}
