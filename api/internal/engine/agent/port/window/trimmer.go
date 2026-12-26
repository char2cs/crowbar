package window

import "context"

type Trimmer interface {
	Window(
		ctx context.Context,
		chatID string,
		spec Spec,
		keep []string,
	) (
		after int64,
		err error,
	)
}
