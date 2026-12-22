package hook

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

type Access interface {
	Handle(
		ctx context.Context,
		req hookview.Request,
	) (
		reply hookview.ReplyView,
		err error,
	)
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
