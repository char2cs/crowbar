package file

import "context"

type Viewer interface {
	Tree(
		ctx context.Context,
		id string,
		dir string,
	) (
		nodes []Node,
		err error,
	)
	Watch(
		ctx context.Context,
		id string,
		key string,
	) error
	Unwatch(
		key string,
	)
}
