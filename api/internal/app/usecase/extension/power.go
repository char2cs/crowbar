package extension

import "context"

type Power interface {
	Enable(
		ctx context.Context,
		id string,
	) error
	Disable(
		ctx context.Context,
		id string,
	) error
	Restart(
		id string,
	) error
}
