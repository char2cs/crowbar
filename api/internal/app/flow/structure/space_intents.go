package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

type SpaceIntents interface {
	Store(
		ctx context.Context,
		id string,
		intent fact.Intent,
	) error
}
