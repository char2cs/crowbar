package action

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
)

type Performer interface {
	Action(
		ctx context.Context,
		req extuiview.ActionRequest,
	) (
		extuiview.ActionResult,
		error,
	)
}
