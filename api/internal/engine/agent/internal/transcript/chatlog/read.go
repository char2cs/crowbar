package chatlog

import (
	"context"
	"errors"
)

var ErrChatLogThreadAbsent = errors.New("transcript: chat log: thread not found")

type Read interface {
	ReadChatLog(
		ctx context.Context,
		threadID string,
	) (
		out []Turn,
		err error,
	)
}
