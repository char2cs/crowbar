package handoff

import (
	"context"
)

type Lineage interface {
	Ancestors(
		ctx context.Context,
		threadID string,
	) (
		[]string,
		error,
	)
}
