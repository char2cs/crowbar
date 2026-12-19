package admin

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Package interface {
	Install(
		ctx context.Context,
		path string,
	) (
		installed *registry.Record,
		err error,
	)
	BeginRemoval(
		ctx context.Context,
		id domain.ExtensionID,
	) error
	Remove(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
