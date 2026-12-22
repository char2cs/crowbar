package processport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type ProcessLeases interface {
	FailCall(
		ctx context.Context,
		trace trace.ID,
		reason string,
	) error
}
