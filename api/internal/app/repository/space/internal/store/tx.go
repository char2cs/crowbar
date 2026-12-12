package store

import (
	"context"
	"fmt"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Tx struct {
	tx adapterstore.Tx[Record, string]
}

func (t Tx) All(
	ctx context.Context,
) (
	spaces []space.Space,
	err error,
) {
	records, err := t.tx.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("space tx: all: %w", err)
	}
	return spacesOf(records), nil
}

func (t Tx) Save(
	ctx context.Context,
	s space.Space,
) error {
	if err := t.tx.Save(ctx, recordOf(s)); err != nil {
		return fmt.Errorf("space tx: save %s: %w", s.ID, err)
	}
	return nil
}

func (t Tx) Delete(
	ctx context.Context,
	id string,
) error {
	if err := t.tx.Delete(ctx, id); err != nil {
		return fmt.Errorf("space tx: delete %s: %w", id, err)
	}
	return nil
}
