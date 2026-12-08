package contract

import "context"

type FoldersCall interface {
	Writes(
		ctx context.Context,
	) *KeyedWrites

	OpenOperation(
		ctx context.Context,
	) (
		id string,
	)

	InPrepare(
		ctx context.Context,
	) bool
}
