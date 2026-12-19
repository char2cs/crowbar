package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type QueueRecords interface {
	Find(
		ctx context.Context,
		id extension.ID,
	) (
		*registry.Record,
		error,
	)
}
