package handoff

import (
	"context"
)

type Conversations interface {
	AssembleFresh(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
