package admin

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Process interface {
	Boot(
		ctx context.Context,
	) (
		blamed []extension.ID,
		err error,
	)
	Drain(
		ctx context.Context,
		id extension.ID,
	) error
	Shutdown(
		ctx context.Context,
	) error
}
