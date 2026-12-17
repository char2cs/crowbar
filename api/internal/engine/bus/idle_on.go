//go:build testhooks

package bus

import (
	"context"
	"fmt"
)

func (b *Bus) Idle(
	ctx context.Context,
) error {
	for {
		if err := b.gauge.Wait(ctx); err != nil {
			return fmt.Errorf("bus: idle: %w", err)
		}
		relayed := b.gauge.Total()
		if err := b.Drain(ctx); err != nil {
			return fmt.Errorf("bus: idle: %w", err)
		}
		if b.gauge.Total() == relayed {
			return nil
		}
	}
}
