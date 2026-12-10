package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type LedgerWindow interface {
	Window(
		ctx context.Context,
		chatID string,
		spec model.WindowSpec,
		keep []string,
	) (
		after int64,
		err error,
	)
}
