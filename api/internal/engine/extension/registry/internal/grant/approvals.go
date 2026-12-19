package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Approvals struct {
	books  Books
	atomic port.StoreAtomic[Book, extension.ID]
}

func New(
	books Books,
	atomic port.StoreAtomic[Book, extension.ID],
) *Approvals {
	return &Approvals{books: books, atomic: atomic}
}

func (a *Approvals) mutate(
	ctx context.Context,
	owner extension.ID,
	change func(book *Book) error,
) error {
	return a.atomic.Atomically(ctx, func(tx port.StoreTx[Book, extension.ID]) error {
		book, err := tx.FindByKey(ctx, owner)
		if err != nil {
			return fmt.Errorf("grant: find %s: %w", owner, err)
		}
		if book == nil {
			return Unknown{ID: owner.String()}
		}
		if err = change(book); err != nil {
			return err
		}
		if err = tx.Save(ctx, *book); err != nil {
			return fmt.Errorf("grant: save %s: %w", owner, err)
		}
		return nil
	})
}
