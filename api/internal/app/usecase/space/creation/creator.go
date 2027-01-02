package creation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Creator interface {
	Create(
		ctx context.Context,
		id string,
		name string,
		root string,
		theme string,
	) (
		space.Space,
		error,
	)
}
