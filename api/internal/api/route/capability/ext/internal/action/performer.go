package action

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
)

type Performer interface {
	Action(
		ctx context.Context,
		req extui.ActionRequest,
	) (
		extui.ActionResult,
		error,
	)
}
