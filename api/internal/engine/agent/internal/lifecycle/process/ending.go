package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Ending interface {
	MarkEnding(
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		ok bool,
	)
	EndMarked(
		ctx context.Context,
		runner model.Runner,
	) error
	Retire(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		err error,
	)
}
