package contract

import (
	"context"
	"encoding/json"
)

type Bridge interface {
	Attach(peer Peer) Session
	Do(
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
