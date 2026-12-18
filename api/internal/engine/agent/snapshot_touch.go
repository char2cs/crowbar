package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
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
	_ domain.AgentTerminalWait,
) {
	s.Touch(context.Background(), threadID)
}
