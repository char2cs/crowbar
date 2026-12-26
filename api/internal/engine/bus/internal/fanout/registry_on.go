//go:build testhooks

package fanout

import "context"

func (r *Registry) Wait(
	ctx context.Context,
) error {
	return r.gauge.Wait(ctx)
}
