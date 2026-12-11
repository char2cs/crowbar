package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

type SpaceIntents interface {
	Store(
		ctx context.Context,
		id string,
		intent operation.Intent,
	) error
}
