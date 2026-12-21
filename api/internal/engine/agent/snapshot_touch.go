package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type snapshotTouch struct {
	root *stages
}

func (s snapshotTouch) Touch(
	ctx context.Context,
	threadID string,
) {
	s.root.snapshot.changes.Touch(ctx, threadID)
}

func (s snapshotTouch) Publish(
	threadID string,
	_ terminal.Wait,
) {
	s.Touch(context.Background(), threadID)
}
