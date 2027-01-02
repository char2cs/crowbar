package port

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type MoveWaits interface {
	Latest(
		ctx context.Context,
		thread string,
	) (
		move ledgermove.Move,
		found bool,
		err error,
	)
	LetIn(
		ctx context.Context,
		space string,
		parent string,
		row string,
		following []string,
	) error
}
