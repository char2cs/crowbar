package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Tx struct {
	rows adapterstore.Tx[row, string]
}

func (t Tx) Find(
	ctx context.Context,
	id string,
) (
	op *domainoperation.Operation,
	err error,
) {
	found, err := t.rows.FindByKey(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: find %s: %w", id, err)
	}
	if found == nil {
		return nil, nil
	}
	mapped, err := found.toOperation()
	if err != nil {
		return nil, fmt.Errorf("repository/operation: decode %s: %w", id, err)
	}
	return &mapped, nil
}

func (t Tx) All(
	ctx context.Context,
) (
	ops []domainoperation.Operation,
	err error,
) {
	rows, err := t.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: list: %w", err)
	}
	return decodeAll(rows)
}

func (t Tx) Save(
	ctx context.Context,
	op domainoperation.Operation,
	fact []byte,
) error {
	mapped, err := fromOperation(op)
	if err != nil {
		return fmt.Errorf("repository/operation: encode %s: %w", op.ID, err)
	}
	if err := t.rows.Save(ctx, mapped); err != nil {
		return fmt.Errorf("repository/operation: save %s: %w", op.ID, err)
	}
	if err := outbox.Append(ctx, t.rows, fact); err != nil {
		return fmt.Errorf("repository/operation: fact %s: %w", op.ID, err)
	}
	return nil
}
