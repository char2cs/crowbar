package apply

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type CommandPackages interface {
	Install(
		ctx context.Context,
		path string,
	) (
		*registry.Record,
		extension.InstallResult,
		error,
	)
	Accept(
		ctx context.Context,
		id extension.ID,
		decision registry.Decision,
	) error
	NeverHeldSecrets(
		ctx context.Context,
		id extension.ID,
	) (
		bool,
		error,
	)
	BeginRemoval(
		ctx context.Context,
		id extension.ID,
	) error
	Remove(
		ctx context.Context,
		id extension.ID,
	) error
}
