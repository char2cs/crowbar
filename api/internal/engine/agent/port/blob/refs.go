package blob

import "context"

type Refs interface {
	RestoreDurableRefs(
		ctx context.Context,
		chatID string,
		text string,
	) (
		string,
		error,
	)
}
