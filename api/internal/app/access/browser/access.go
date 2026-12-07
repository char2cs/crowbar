package browser

import (
	"context"
	"encoding/json"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

type Access interface {
	Attach(peer workbench.Peer) workbench.Session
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
