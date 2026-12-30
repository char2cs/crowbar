package power

import "context"

type Power interface {
	Enable(
		ctx context.Context,
		id string,
		client string,
		reviewed string,
	) error
	Disable(
		ctx context.Context,
		id string,
	) error
	Restart(
		id string,
	) error
}
