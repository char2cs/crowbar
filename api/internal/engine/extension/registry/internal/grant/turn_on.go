package grant

import "context"

func (a *Approvals) TurnOn(
	ctx context.Context,
	turn Turn,
) error {
	return a.mutate(ctx, turn.Extension, func(book *Book) error {
		book.turnOn(turn)
		return nil
	})
}
