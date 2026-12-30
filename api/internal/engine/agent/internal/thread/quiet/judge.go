package quiet

import "context"

type Judge interface {
	Of(
		ctx context.Context,
		threadID string,
	) (
		Verdict,
		error,
	)
}
