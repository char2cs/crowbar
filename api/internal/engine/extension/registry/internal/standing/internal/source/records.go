package source

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type Records interface {
	Find(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		*record.Record,
		error,
	)
}
