package thread

import "context"

type Deleter interface {
	Thread(
		ctx context.Context,
		id string,
	) error
}
