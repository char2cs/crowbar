package grant

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type joinedBooks struct {
	books  store.Joinable[Book, extension.ID]
	native any
}

func (j joinedBooks) Atomically(
	ctx context.Context,
	fn func(tx store.Tx[Book, extension.ID]) error,
) error {
	return j.books.AtomicallyWithin(ctx, j.native, fn)
}
