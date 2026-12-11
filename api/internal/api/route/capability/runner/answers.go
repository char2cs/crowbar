package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Answers interface {
	Holds(
		askID string,
	) bool
	Await(
		ctx context.Context,
		askID string,
	) (
		answer model.HookAnswerView,
		err error,
	)
}
