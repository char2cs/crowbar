package notice

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type Emit interface {
	Emit(
		ctx context.Context,
		threadID string,
		move runner.Move,
		prepare string,
	) error
}
