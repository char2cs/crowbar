package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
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
		thread domain.ThreadID,
		cause error,
	) error
	Dismiss(
		ctx context.Context,
		kind domainoperation.Kind,
		thread domain.ThreadID,
	) error
}
