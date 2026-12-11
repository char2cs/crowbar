package stream

import "context"

type SourceFilesRoots interface {
	Root(
		ctx context.Context,
		key string,
	) (
		root string,
		err error,
	)
}
