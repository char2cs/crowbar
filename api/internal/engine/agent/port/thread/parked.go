package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Parked interface {
	Fail(
		ctx context.Context,
		kind operation.Kind,
		label string,
		thread thread.ID,
		cause error,
	) error
	Failing(
		ctx context.Context,
		kind operation.Kind,
	) (
		[]thread.ID,
		error,
	)
	Dismiss(
		ctx context.Context,
		kind operation.Kind,
		thread thread.ID,
	) error
}
