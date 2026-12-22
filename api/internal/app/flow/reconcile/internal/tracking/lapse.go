package tracking

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (r *follower) applyLapse(
	ctx context.Context,
	fact event.Fact,
) error {
	return r.expiry.Expire(ctx, fact)
}
