package terminal

import (
	"context"

	wire "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/wire"
)

type attachmentAccess struct {
	engine SessionStream
}

func NewAttachment(
	engine SessionStream,
) Attachment {
	return attachmentAccess{engine: engine}
}

func (a attachmentAccess) Exists(
	ctx context.Context,
	sessionID string,
) bool {
	return a.engine.SessionExists(ctx, sessionID)
}

func (a attachmentAccess) Attach(
	ctx context.Context,
	sessionID string,
	reader wire.Reader,
	writer wire.Writer,
) error {
	return a.engine.Attach(ctx, sessionID, reader, writer)
}
