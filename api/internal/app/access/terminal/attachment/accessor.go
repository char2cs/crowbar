package attachment

import (
	"context"
)

type accessor struct {
	engine SessionStream
}

func New(
	engine SessionStream,
) Attachment {
	return accessor{engine: engine}
}

func (a accessor) Exists(
	ctx context.Context,
	sessionID string,
) bool {
	return a.engine.SessionExists(ctx, sessionID)
}

func (a accessor) Attach(
	ctx context.Context,
	sessionID string,
	reader Reader,
	writer Writer,
) error {
	return a.engine.Attach(ctx, sessionID, reader, writer)
}
