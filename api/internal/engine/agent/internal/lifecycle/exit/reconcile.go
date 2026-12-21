package exit

import (
	"context"
)

type Reconcile interface {
	Reconcile(
		ctx context.Context,
		runnerID string,
	) string
}
