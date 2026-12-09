package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type StopEnder interface {
	MarkEnding(
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		ok bool,
	)
	Retire(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		err error,
	)
}
