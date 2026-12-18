package contract

import "context"

type Permissions interface {
	Default(
		ctx context.Context,
	) (
		string,
		error,
	)
	Levels(
		ctx context.Context,
		providerID string,
	) (
		[]string,
		error,
	)
}
