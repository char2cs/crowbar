package port

import "context"

type Seals interface {
	Seal(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
	Unseal(
		id string,
	)
}
