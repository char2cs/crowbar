package thread

import (
	"context"
	"fmt"
)

func (t *Thread) RenameByRunner(
	ctx context.Context,
	runnerID string,
	title string,
	source string,
) error {
	runner, ok := t.deps.Runners.ByRunner(runnerID)
	if !ok {
		return fmt.Errorf("thread: rename by runner %s: %w", runnerID, ErrNoLiveRunner)
	}
	return t.Rename(ctx, runner.CurrentChatID, title, source)
}
