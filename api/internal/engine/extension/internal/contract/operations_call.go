package contract

import "context"

type OperationsCall interface {
	Writes(
		ctx context.Context,
	) *KeyedWrites

	RecordOperation(
		ctx context.Context,
		id string,
	)
}
