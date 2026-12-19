package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (a *Approvals) List(
	ctx context.Context,
	extension extension.ID,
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
