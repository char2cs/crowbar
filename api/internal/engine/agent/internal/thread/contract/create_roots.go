package contract

import "context"

type Roots interface {
	Root(
		ctx context.Context,
		spaceID string,
	) (
		string,
		error,
	)
}
