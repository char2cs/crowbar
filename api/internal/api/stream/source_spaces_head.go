package stream

import "context"

type SourceSpacesHead interface {
	Head(
		ctx context.Context,
	) (
		cursor ReadCursor,
		err error,
	)
}
