package store

import (
	"context"
	"fmt"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Operations struct {
	rows adapterstore.ScopedStore[row, string]
}

func (o Operations) ByID(
	ctx context.Context,
	id string,
) (
	op *domainoperation.Operation,
	err error,
) {
	found, err := o.rows.FindByKey(ctx, id)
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

func (o Operations) All(
	ctx context.Context,
) (
	ops []domainoperation.Operation,
	err error,
) {
	rows, err := o.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: list: %w", err)
	}
	return decodeAll(rows)
}

func (o Operations) Open(
	ctx context.Context,
	kind domainoperation.Kind,
	space string,
) (
	ops []domainoperation.Operation,
	err error,
) {
	var rows []row
	for _, state := range []domainoperation.State{domainoperation.Accepted, domainoperation.Running} {
		found, err := o.rows.FindWhere(ctx, row{Kind: string(kind), Space: space, State: string(state)})
		if err != nil {
			return nil, fmt.Errorf("repository/operation: list open %s: %w", kind, err)
		}
		rows = append(rows, found...)
	}
	return decodeAll(rows)
}

func (o Operations) Atomically(
	ctx context.Context,
	fn func(tx Tx) error,
) error {
	return o.rows.Atomically(ctx, func(tx adapterstore.Tx[row, string]) error {
		return fn(Tx{rows: tx})
	})
}
