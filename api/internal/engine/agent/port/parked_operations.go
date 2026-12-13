package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ParkedOperations interface {
	Fail(
		ctx context.Context,
		kind operation.Kind,
		label string,
		thread domain.ThreadID,
		cause error,
	) error
	Dismiss(
		ctx context.Context,
		kind operation.Kind,
		thread domain.ThreadID,
	) error
}
