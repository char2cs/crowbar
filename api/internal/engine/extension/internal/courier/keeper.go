package courier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Keeper interface {
	Undelivered(
		ctx context.Context,
		id extension.ID,
	) (
		errands []Errand,
		err error,
	)
	Delivered(
		ctx context.Context,
		errand Errand,
	) error
}
