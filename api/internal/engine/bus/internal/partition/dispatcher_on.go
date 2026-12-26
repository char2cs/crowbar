//go:build testhooks

package partition

import "context"

func (d *Dispatcher[E]) Wait(
	ctx context.Context,
) error {
	return d.gauge.Wait(ctx)
}
