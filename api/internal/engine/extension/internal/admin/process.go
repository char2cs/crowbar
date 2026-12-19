package admin

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Process interface {
	Boot(
		ctx context.Context,
	) (
		blamed []domain.ExtensionID,
		err error,
	)
	Drain(
		ctx context.Context,
		id domain.ExtensionID,
	) error
	Shutdown(
		ctx context.Context,
	) error
}
