package chat

import "context"

type Logs interface {
	ReadChatLog(
		ctx context.Context,
		threadID string,
	) (
		[]Turn,
		error,
	)
	Mentioned(
		ctx context.Context,
		threadID string,
		mentionedID string,
	) (
		bool,
		error,
	)
}
