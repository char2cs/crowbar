package grant

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (a *Approvals) Update(
	ctx context.Context,
	extension domain.ExtensionID,
	next Ask,
) (
	verdict Verdict,
	err error,
) {
	err = a.mutate(ctx, extension, func(book *Book) error {
		if !Diff(book.Ask, next).Empty() {
			verdict = ReviewRequired
			return nil
		}
		book.Ask = next
		book.retain(next)
		verdict = Applied
		return nil
	})
	return verdict, err
}

func (a *Approvals) Accept(
	ctx context.Context,
	extension domain.ExtensionID,
	next Ask,
	decision Decision,
) error {
	return a.mutate(ctx, extension, func(book *Book) error {
		book.accept(next, decision)
		return nil
	})
}
