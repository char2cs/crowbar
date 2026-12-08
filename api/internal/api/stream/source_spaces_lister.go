package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type SourceSpacesLister interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
