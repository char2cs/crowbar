package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type UnviewedEnder interface {
	MarkEnding(
		runner session.Runner,
		cause string,
	) (
		exited <-chan struct{},
		ok bool,
	)
	EndMarked(
		ctx context.Context,
		runner session.Runner,
	) error
}
