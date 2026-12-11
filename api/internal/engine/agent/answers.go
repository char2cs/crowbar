package agent

import "context"

func (r *Runners) Holds(
	askID string,
) bool {
	return r.desk.Holds(askID)
}

func (r *Runners) Await(
	ctx context.Context,
	askID string,
) (
	stdout []byte,
	err error,
) {
	return r.desk.Await(ctx, askID)
}
