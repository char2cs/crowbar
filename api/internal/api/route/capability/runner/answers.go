package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

type Answers interface {
	Holds(
		askID string,
	) bool
	Await(
		ctx context.Context,
		askID string,
	) (
		answer hookview.AnswerView,
		err error,
	)
}
