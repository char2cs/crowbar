package workdir

import (
	"context"
)

type RunnerDivider interface {
	Divide(
		ctx context.Context,
		threadID string,
		kind string,
		detail string,
	)
}
