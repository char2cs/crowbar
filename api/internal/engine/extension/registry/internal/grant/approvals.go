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
