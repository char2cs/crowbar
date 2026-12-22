package persistport

import "context"

type Atomic interface {
	Atomically(
		ctx context.Context,
		fn func(session Session) error,
	) error
}
