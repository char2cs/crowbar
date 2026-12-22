package file

import "context"

type Viewer interface {
	Watch(
		ctx context.Context,
		id string,
		key string,
	) error
	Unwatch(
		key string,
	)
}
