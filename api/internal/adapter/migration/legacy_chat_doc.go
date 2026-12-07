package migration

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/asynx"
)

const (
	legacyChatSchema = 2
	chatTurnVersion  = 1
)

type legacyChatDoc struct {
	ID        string `json:"id"`
	Workspace string `json:"workspaceId"`
	ParentID  string `json:"parentId,omitempty"`
	Order     int    `json:"order"`
}

func keepChatPlacement(
	builder *asynx.Builder[legacyChatDoc],
) {
	builder.WithSchemaVersion(legacyChatSchema).WithUpcaster(chatTurnVersion, dropTurnState)
}

func dropTurnState(
	_ context.Context,
	_ string,
	patches []byte,
) (
	kept []byte,
	err error,
) {
	var ops []map[string]any
	if err = json.Unmarshal(patches, &ops); err != nil {
		return nil, fmt.Errorf("migration: upcast: decode patches: %w", err)
	}
	remaining := ops[:0]
	for _, op := range ops {
		path, _ := op["path"].(string)
		if !isTurnStatePath(path) {
			remaining = append(remaining, op)
		}
	}
	if kept, err = json.Marshal(remaining); err != nil {
		return nil, fmt.Errorf("migration: upcast: encode patches: %w", err)
	}
	return kept, nil
}

func isTurnStatePath(
	path string,
) bool {
	switch path {
	case "/working", "/currentTurnStarted", "/lastActivityAt", "/asyncWork", "/ledgerCursor":
		return true
	}
	return false
}
