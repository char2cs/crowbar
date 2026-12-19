package agent

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Operations interface {
	OpenCreates(
		ctx context.Context,
	) (
		[]string,
		error,
	)
	Fail(
		ctx context.Context,
		kind domainoperation.Kind,
		label string,
		thread domainthread.ID,
		cause error,
	) error
	Dismiss(
		ctx context.Context,
		kind domainoperation.Kind,
		thread domainthread.ID,
	) error
}
