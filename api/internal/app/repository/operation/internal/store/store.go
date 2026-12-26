package store

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	operations Operations,
	err error,
) {
	rows, err := gormstore.NewFromDB[row, string](db)
	if err != nil {
		return Operations{}, fmt.Errorf("repository/operation: store: %w", err)
	}
	if _, err := outbox.New(ctx, db); err != nil {
		return Operations{}, fmt.Errorf("repository/operation: outbox: %w", err)
	}
	return Operations{rows: rows}, nil
}

func decodeAll(
	rows []row,
) (
	ops []domainoperation.Operation,
	err error,
) {
	ops = make([]domainoperation.Operation, 0, len(rows))
	for _, r := range rows {
		mapped, err := r.toOperation()
		if err != nil {
			return nil, fmt.Errorf("repository/operation: decode %s: %w", r.ID, err)
		}
		ops = append(ops, mapped)
	}
	slices.SortStableFunc(ops, compareUpdated)
	return ops, nil
}

func compareUpdated(
	a domainoperation.Operation,
	b domainoperation.Operation,
) int {
	return a.UpdatedAt.Compare(b.UpdatedAt)
}
