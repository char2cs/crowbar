package halt

import "context"

type Halt interface {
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
