package ingest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type threadTitles struct {
	rename func(
		ctx context.Context,
		threadID string,
		title string,
		source string,
	) error
}

func NewThreadTitles(
	rename func(
		ctx context.Context,
		threadID string,
		title string,
		source string,
	) error,
) thread.Titles {
	return threadTitles{rename: rename}
}

func (t threadTitles) RenameThread(
	ctx context.Context,
	threadID string,
	title string,
	source string,
) error {
	return t.rename(ctx, threadID, title, source)
}
