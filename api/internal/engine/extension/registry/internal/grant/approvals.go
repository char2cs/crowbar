package grant

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Approvals struct {
	books  Books
	atomic store.Atomic[Book, domainextension.ID]
}

func New(
	books Books,
	atomic store.Atomic[Book, domainextension.ID],
) *Approvals {
	return &Approvals{books: books, atomic: atomic}
}

func (a *Approvals) mutate(
	ctx context.Context,
	extension domainextension.ID,
	change func(book *Book) error,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, domainextension.ID]) error {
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
	extension domainextension.ID,
	ask Ask,
) error {
	return a.store(ctx, newBook(extension, ask))
}

func (a *Approvals) RegisterBundled(
	ctx context.Context,
	extension domainextension.ID,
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
	extension domainextension.ID,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, domainextension.ID]) error {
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
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, domainextension.ID]) error {
		if err := tx.Save(ctx, book); err != nil {
			return fmt.Errorf("grant: register %s: %w", book.Extension, err)
		}
		return nil
	})
}

func (a *Approvals) Owner(
	id string,
) (
	extension domainextension.ID,
	err error,
) {
	extension, _, err = ParseID(id)
	return extension, err
}

func (a *Approvals) List(
	ctx context.Context,
	extension domainextension.ID,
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
