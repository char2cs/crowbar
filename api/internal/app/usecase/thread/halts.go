package thread

import "context"

type Halts interface {
	Stop(
		ctx context.Context,
		id string,
	) error
	Kill(
		ctx context.Context,
		id string,
	) error
	StopShell(
		ctx context.Context,
		id string,
		shellID string,
	) error
}
