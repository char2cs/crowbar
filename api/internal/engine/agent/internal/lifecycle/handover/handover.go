package handover

import (
	"context"
)

type Handover interface {
	HandOver(
		runnerID string,
	)
	HasAnother(
		runnerID string,
	) bool

	ExitUnlessAnother(
		ctx context.Context,
		runnerID string,
	)
}
