//go:build testhooks

package bus

import (
	"context"
	"fmt"
)

func (b *Bus) Idle(
	ctx context.Context,
) error {
	return b.await(ctx, b.gauge.Wait)
}

func (b *Bus) Rest(
	ctx context.Context,
) error {
	return b.await(ctx, b.gauge.Rest)
}

func (b *Bus) await(
	ctx context.Context,
	settled func(ctx context.Context) error,
) error {
	for {
		if err := settled(ctx); err != nil {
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
