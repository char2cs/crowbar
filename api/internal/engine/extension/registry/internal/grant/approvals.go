package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Approvals struct {
	books  Books
	atomic store.StoreAtomic[Book, domain.ExtensionID]
}

func New(
	books Books,
	atomic store.StoreAtomic[Book, domain.ExtensionID],
) *Approvals {
	return &Approvals{books: books, atomic: atomic}
}

func (a *Approvals) mutate(
	ctx context.Context,
	extension domain.ExtensionID,
	change func(book *Book) error,
) error {
	return a.atomic.Atomically(ctx, func(tx store.StoreTx[Book, domain.ExtensionID]) error {
		book, err := tx.FindByKey(ctx, extension)
		if err != nil {
			return fmt.Errorf("grant: find %s: %w", extension, err)
		}
		if book == nil {
			return Unknown{ID: extension.String()}
		}
		if err = change(book); err != nil {
			return err
		}
		if err = tx.Save(ctx, *book); err != nil {
			return fmt.Errorf("grant: save %s: %w", extension, err)
		}
		return nil
	})
}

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

func (a *Approvals) Owner(
	id string,
) (
	extension domain.ExtensionID,
	err error,
) {
	extension, _, err = ParseID(id)
	return extension, err
}

func (a *Approvals) List(
	ctx context.Context,
	extension domain.ExtensionID,
) (
	grants []Grant,
	err error,
) {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return nil, fmt.Errorf("grant: list %s: %w", extension, err)
	}
	if book == nil {
		return nil, nil
	}
	return book.Grants, nil
}

type Books interface {
	FindByKey(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		*Book,
		error,
	)
}
