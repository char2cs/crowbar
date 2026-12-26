package extui

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Access interface {
	File(
		id extension.ID,
		rel string,
	) (
		file extuiview.File,
		err error,
	)
	Action(
		ctx context.Context,
		req extuiview.ActionRequest,
	) (
		result extuiview.ActionResult,
		err error,
	)
}
