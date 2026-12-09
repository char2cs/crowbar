package protocol

import (
	"context"
	"log/slog"
)

const apidriverMethodNotFound = -32601

func (drv *ApidriverDriver) refuseUnmapped(
	ctx context.Context,
	conn apidriverReplier,
	frame JSONRPCFrame,
) {
	if frame.ID == nil {
		return
	}
	if err := conn.ReplyError(frame.ID, apidriverMethodNotFound, "method not found: "+frame.Method); err != nil {
		slog.DebugContext(ctx, "apidriver: refuse unmapped request",
			"provider", drv.spec.ID, "method", frame.Method, "err", err)
	}
}
