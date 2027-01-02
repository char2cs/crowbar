package window

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Trimmer interface {
	Window(
		ctx context.Context,
		chatID string,
		spec Spec,
	) (
		after int64,
		err error,
	)
	Earlier(
		ctx context.Context,
		chatID string,
		turnIDs []string,
		upto int64,
		limit int,
	) (
		[]row.Row,
		error,
	)
}
