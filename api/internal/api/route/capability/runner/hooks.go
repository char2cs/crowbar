package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

type Hooks interface {
	Handle(
		ctx context.Context,
		req hookview.Request,
	) (
		hookview.ReplyView,
		error,
	)
}
