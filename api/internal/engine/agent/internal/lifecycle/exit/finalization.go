package exit

import (
	"context"
)

type Finalization interface {
	Finalize(
		ctx context.Context,
		runnerID string,
	) string
}
