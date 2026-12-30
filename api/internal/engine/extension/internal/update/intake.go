package update

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Intake interface {
	Install(
		ctx context.Context,
		path string,
	) (
		installed *registry.Record,
		result extension.InstallResult,
		err error,
	)
	Accept(
		ctx context.Context,
		id extension.ID,
		decision registry.Decision,
	) error
}
