package model

import (
	"context"
	"encoding/json"
)

type Bridge interface {
	Attach(peer Peer) Session
	Call(
		ctx context.Context,
		threadID string,
		op string,
		tabID string,
		args json.RawMessage,
	) (
		result json.RawMessage,
		err error,
	)
	Tabs(threadID string) json.RawMessage
}
