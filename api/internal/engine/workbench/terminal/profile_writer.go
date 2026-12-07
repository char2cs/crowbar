package terminal

import "context"

type ProfileWriter interface {
	Create(
		ctx context.Context,
		profile StoreProfile,
	) (
		StoreProfile,
		error,
	)
	Update(
		ctx context.Context,
		profile StoreProfile,
	) (
		StoreProfile,
		error,
	)
	Delete(
		ctx context.Context,
		id string,
	) error
}
