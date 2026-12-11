package bus

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (b *Bus) Emit(
	ctx context.Context,
	tx any,
	fact event.Fact,
) error {
	return b.Publish(ctx, tx, fact)
}
