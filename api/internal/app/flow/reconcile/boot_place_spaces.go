package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type BootPlaceSpaces interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
