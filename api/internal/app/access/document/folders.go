package document

import "context"

type Folders interface {
	Place(
		ctx context.Context,
		threadID string,
	) (
		place Place,
		err error,
	)
}
