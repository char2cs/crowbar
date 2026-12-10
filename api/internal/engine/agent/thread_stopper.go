package agent

import "context"

type threadStopper struct {
	root *stages
}

func (t threadStopper) Stop(
	ctx context.Context,
	threadID string,
) error {
	return t.root.stop.thread.Stop(ctx, threadID)
}
