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

func (r *Registry) IdentifyAll(
	ctx context.Context,
) error {
	return r.records.IdentifyAll(ctx)
}
