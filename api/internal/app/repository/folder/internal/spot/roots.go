package spot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Roots interface {
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
