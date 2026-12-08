package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ProcessLeases interface {
	FailCall(
		ctx context.Context,
		trace domain.TraceID,
		reason string,
	) error
}
