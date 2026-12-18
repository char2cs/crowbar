package rename

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func (o *Renamer) RenameByRunner(
	ctx context.Context,
	runnerID string,
	title string,
	source string,
) error {
	runner, ok := o.deps.Runners.ByRunner(runnerID)
	if !ok {
		return fmt.Errorf("thread: rename by runner %s: %w", runnerID, fault.ErrNoLiveRunner)
	}
	return o.Rename(ctx, runner.CurrentChatID, title, source)
}
