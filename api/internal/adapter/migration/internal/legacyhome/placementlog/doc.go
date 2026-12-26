package placementlog

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/asynx"
)

const (
	readerChatSchema    = 3
	turnStateChatSchema = 1
	wholeChatSchema     = 2
)

type Doc struct {
	ID        string `json:"id"`
	Workspace string `json:"workspaceId"`
	ParentID  string `json:"parentId,omitempty"`
	Order     int    `json:"order"`
}

func KeepChatPlacement(
	builder *asynx.Builder[Doc],
) {
	builder.WithSchemaVersion(readerChatSchema).
		WithUpcaster(turnStateChatSchema, keepPlacementPatches).
		WithUpcaster(wholeChatSchema, keepPlacementPatches)
}

func keepPlacementPatches(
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
		if isDocPath(path) {
			remaining = append(remaining, op)
		}
	}
	if kept, err = json.Marshal(remaining); err != nil {
		return nil, fmt.Errorf("migration: upcast: encode patches: %w", err)
	}
	return kept, nil
}

func isDocPath(
	path string,
) bool {
	switch path {
	case "/id", "/workspaceId", "/parentId", "/order":
		return true
	}
	return false
}
