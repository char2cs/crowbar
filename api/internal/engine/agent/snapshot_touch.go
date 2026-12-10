package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type snapshotTouch struct {
	root *stages
}

func (s snapshotTouch) Touch(
	ctx context.Context,
	threadID string,
) {
	s.root.snapshot.Touch(ctx, threadID)
}

func (s snapshotTouch) Publish(
	threadID string,
	_ transcript.AliasAgentTerminalWait,
) {
	s.Touch(context.Background(), threadID)
}
