package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

func (a *Approvals) Register(
	ctx context.Context,
	owner extension.ID,
	ask Ask,
) error {
	return a.store(ctx, newBook(owner, ask))
}

func (a *Approvals) RegisterBundled(
	ctx context.Context,
	owner extension.ID,
	ask Ask,
	decision Decision,
) error {
	book := newBook(owner, ask)
	for index := range book.Grants {
		book.approve(index, decision, BasisInstall)
	}
	return a.store(ctx, book)
}

func (a *Approvals) Remove(
	ctx context.Context,
	owner extension.ID,
) error {
	return a.atomic.Atomically(ctx, func(tx port.StoreTx[Book, extension.ID]) error {
		if err := tx.Delete(ctx, owner); err != nil {
			return fmt.Errorf("grant: remove %s: %w", owner, err)
		}
		return nil
	})
}

func (a *Approvals) store(
	ctx context.Context,
	book Book,
) error {
	return a.atomic.Atomically(ctx, func(tx port.StoreTx[Book, extension.ID]) error {
		if err := tx.Save(ctx, book); err != nil {
			return fmt.Errorf("grant: register %s: %w", book.Extension, err)
		}
		return nil
	})
}
