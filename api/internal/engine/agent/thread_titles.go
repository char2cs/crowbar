package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type threadTitles struct {
	thread *thread.Thread
}

func (t threadTitles) RenameThread(
	ctx context.Context,
	threadID string,
	title string,
	source string,
) error {
	return t.thread.Rename(ctx, threadID, title, source)
}
