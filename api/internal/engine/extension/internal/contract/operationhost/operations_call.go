package operationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
)

type OperationsCall interface {
	Writes(
		ctx context.Context,
	) *keyed.Writes

	RecordOperation(
		ctx context.Context,
		id string,
	)
}
