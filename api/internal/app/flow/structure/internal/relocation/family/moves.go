package family

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type Moves interface {
	Latest(
		ctx context.Context,
		thread string,
	) (
		move ledgermove.Move,
		found bool,
		err error,
	)
}
