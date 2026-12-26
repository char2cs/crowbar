package cancellation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Canceller interface {
	Cancel(
		ctx context.Context,
		id extension.ID,
	) error
}
