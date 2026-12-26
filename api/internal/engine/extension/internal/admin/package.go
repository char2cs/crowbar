package admin

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Package interface {
	Install(
		ctx context.Context,
		path string,
	) (
		installed *registry.Record,
		result extension.InstallResult,
		err error,
	)
	NeverHeldSecrets(
		ctx context.Context,
		id extension.ID,
	) (
		never bool,
		err error,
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
