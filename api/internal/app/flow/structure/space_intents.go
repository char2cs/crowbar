package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type SpaceIntents interface {
	Store(
		ctx context.Context,
		id string,
		intent fact.Intent,
	) error
}
