package presence

import "context"

type Presence interface {
	Start(
		ctx context.Context,
	) error
}
