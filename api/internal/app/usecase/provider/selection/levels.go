package selection

import "context"

type Levels interface {
	DefaultPermissionLevel(
		ctx context.Context,
	) (
		level string,
		err error,
	)
	SetDefaultPermissionLevel(
		ctx context.Context,
		level string,
	) error
}
