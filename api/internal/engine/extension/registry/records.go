package registry

import "context"

func (r *Registry) List(
	ctx context.Context,
) (
	[]*Record,
	error,
) {
	return r.records.List(ctx)
}
