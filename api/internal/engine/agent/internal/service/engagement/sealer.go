package engagement

import "context"

type Sealer interface {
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
