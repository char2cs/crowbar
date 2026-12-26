package unviewed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type RunnerEnder interface {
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
}
