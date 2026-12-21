package exporter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Lifecycle interface {
	Activate(
		ctx context.Context,
		built model.Context,
	) (
		err error,
	)
	Deactivate(
		ctx context.Context,
	) (
		err error,
	)
}
