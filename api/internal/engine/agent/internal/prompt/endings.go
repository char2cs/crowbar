package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Endings interface {
	MarkEnding(
		runner model.Runner,
		cause string,
	) (
		retiring bool,
	)
	EndMarked(
		ctx context.Context,
		runner model.Runner,
	) error
}
