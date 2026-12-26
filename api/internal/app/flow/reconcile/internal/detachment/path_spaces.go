package detachment

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type PathSpaces interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
