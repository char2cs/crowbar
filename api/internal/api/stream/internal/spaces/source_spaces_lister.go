package spaces

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Lister interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
