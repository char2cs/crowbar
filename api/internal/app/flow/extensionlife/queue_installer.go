package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type QueueInstaller interface {
	Install(
		ctx context.Context,
		path string,
	) (
		*registry.Record,
		error,
	)
	Uninstall(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
