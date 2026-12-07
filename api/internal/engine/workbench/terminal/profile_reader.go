package terminal

import "context"

type ProfileReader interface {
	List(
		ctx context.Context,
	) (
		[]StoreProfile,
		error,
	)
	Get(
		ctx context.Context,
		id string,
	) (
		StoreProfile,
		bool,
		error,
	)
}
