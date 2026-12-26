package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Reader interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
