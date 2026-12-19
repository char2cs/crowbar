package source

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type Records interface {
	Find(
		ctx context.Context,
		id extension.ID,
	) (
		*record.Entry,
		error,
	)
}
