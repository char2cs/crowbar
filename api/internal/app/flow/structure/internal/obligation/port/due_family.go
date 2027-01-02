package port

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type DueFamily interface {
	CallBack(
		ctx context.Context,
		id string,
		failed ledgermove.Move,
	) error
}
