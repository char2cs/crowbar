package wake

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

type waitPublisher struct {
	touch progress.Snapshots
	wake  func(ctx context.Context, threadID string)
}

func NewWaitPublisher(
	changes *late.Late[store.Changes],
	queue *late.Late[due.Drive],
) func(
	threadID string,
	wait terminal.Wait,
) {
	return waitPublisher{touch: relay.NewSnapshotTouch(changes), wake: NewQueueWake(queue)}.publish
}

func (p waitPublisher) publish(
	threadID string,
	wait terminal.Wait,
) {
	ctx := context.Background()
	p.touch.Touch(ctx, threadID)
	if !wait.Waiting {
		p.wake(ctx, threadID)
	}
}
