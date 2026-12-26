package creation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
)

type Creation interface {
	Create(
		ctx context.Context,
		req CreateRequest,
	) (
		view threadview.View,
		err error,
	)
}
