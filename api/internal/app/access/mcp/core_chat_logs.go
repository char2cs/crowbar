package mcp

import "context"

type CoreChatLogs interface {
	ReadChatLog(
		ctx context.Context,
		threadID string,
	) (
		[]CoreChatTurn,
		error,
	)
}
