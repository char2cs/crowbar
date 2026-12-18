package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

func (a *Approvals) Register(
	ctx context.Context,
	extension domain.ExtensionID,
	ask Ask,
) error {
	return a.store(ctx, newBook(extension, ask))
}

func (a *Approvals) RegisterBundled(
	ctx context.Context,
	extension domain.ExtensionID,
	ask Ask,
	decision Decision,
) error {
	book := newBook(extension, ask)
	for index := range book.Grants {
		book.approve(index, decision, BasisInstall)
	}
	return a.store(ctx, book)
}

func (a *Approvals) Remove(
	ctx context.Context,
	extension domain.ExtensionID,
) error {
	return a.atomic.Atomically(ctx, func(tx store.StoreTx[Book, domain.ExtensionID]) error {
		if err := tx.Delete(ctx, extension); err != nil {
			return fmt.Errorf("grant: remove %s: %w", extension, err)
		}
		return nil
	})
}

func (a *Approvals) store(
	ctx context.Context,
	book Book,
) error {
	return a.atomic.Atomically(ctx, func(tx store.StoreTx[Book, domain.ExtensionID]) error {
		if err := tx.Save(ctx, book); err != nil {
			return fmt.Errorf("grant: register %s: %w", book.Extension, err)
		}
		return nil
	})
}
