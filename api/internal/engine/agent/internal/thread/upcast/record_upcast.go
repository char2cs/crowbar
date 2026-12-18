package upcast

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

const (
	SchemaVersion          = 3
	placementTurnSchema    = 1
	workspaceAndTypeSchema = 2
)

func placementTurnPaths() []string {
	return []string{
		"/parentId",
		"/order",
		"/working",
		"/currentTurnStarted",
		"/lastActivityAt",
		"/asyncWork",
		"/ledgerCursor",
	}
}

func workspaceAndTypePaths() []string {
	return []string{
		"/workspaceId",
		"/ownsWorkspace",
		"/repoId",
		"/type",
	}
}

func RetiredFields(
	b *asynx.Builder[record.Record],
) {
	b.WithSchemaVersion(SchemaVersion).
		WithUpcaster(placementTurnSchema, dropping(placementTurnPaths())).
		WithUpcaster(workspaceAndTypeSchema, dropping(workspaceAndTypePaths()))
}

func dropping(
	paths []string,
) asynxModels.Upcaster {
	return func(
		_ context.Context,
		_ string,
		patches []byte,
	) (
		[]byte,
		error,
	) {
		return dropPatches(patches, paths)
	}
}

func dropPatches(
	patches []byte,
	paths []string,
) (
	[]byte,
	error,
) {
	var ops []map[string]any
	if err := json.Unmarshal(patches, &ops); err != nil {
		return nil, fmt.Errorf("thread: upcast: decode patches: %w", err)
	}
	out, err := json.Marshal(slices.DeleteFunc(ops, func(op map[string]any) bool { return retired(op, paths) }))
	if err != nil {
		return nil, fmt.Errorf("thread: upcast: encode patches: %w", err)
	}
	return out, nil
}

func retired(
	op map[string]any,
	paths []string,
) bool {
	path, _ := op["path"].(string)
	return slices.Contains(paths, path)
}
