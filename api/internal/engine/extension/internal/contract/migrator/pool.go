package migrator

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Pool interface {
	Exclusive(
		ctx context.Context,
		extension domain.ExtensionID,
		run func(ctx context.Context) error,
	) error
}
