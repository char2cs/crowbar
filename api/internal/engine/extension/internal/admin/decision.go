package admin

import (
	"context"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Decision interface {
	Accept(
		ctx context.Context,
		id domain.ExtensionID,
		decision registry.Decision,
	) error
	Open(
		id domain.ExtensionID,
		rel string,
	) (
		*os.File,
		error,
	)
	UIDigest(
		id domain.ExtensionID,
	) (
		digest map[string]string,
		err error,
	)
}
