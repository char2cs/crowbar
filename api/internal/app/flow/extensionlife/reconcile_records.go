package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type ReconcileRecords interface {
	List(
		ctx context.Context,
	) (
		[]registry.Record,
		error,
	)
}
