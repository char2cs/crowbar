package browser

import (
	"context"
	"encoding/json"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

type bridgeAccess struct {
	bridge workbench.Bridge
}

func (a bridgeAccess) Attach(peer workbench.Peer) (
	session workbench.Session,
) {
	return a.bridge.Attach(peer)
}

func (a bridgeAccess) Do(
	ctx context.Context,
	threadID string,
	op string,
	tabID string,
	args json.RawMessage,
) (
	result json.RawMessage,
	err error,
) {
	return a.bridge.Do(ctx, threadID, op, tabID, args)
}

func (a bridgeAccess) Tabs(threadID string) (
	raw json.RawMessage,
) {
	return a.bridge.Tabs(threadID)
}
