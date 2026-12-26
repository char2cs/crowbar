package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type Request interface {
	Request(
		ctx context.Context,
		threadID string,
		move runner.Move,
	) (
		ready bool,
		err error,
	)
}
