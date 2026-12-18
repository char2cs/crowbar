package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type StopEnder interface {
	MarkEnding(
		runner session.Runner,
		cause string,
	) (
		exited <-chan struct{},
		ok bool,
	)
	Retire(
		ctx context.Context,
		runner session.Runner,
		cause string,
	) (
		exited <-chan struct{},
		err error,
	)
}
