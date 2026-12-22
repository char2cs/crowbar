package structure_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestRename_CarriesTheRequestTrace(t *testing.T) {
	w := renameWorld()
	ctx := trace.WithID(context.Background(), "trace-9")

	err := structure.NewRenamer(w.repo, w.extensions, w.extensions, w.extensions).Rename(ctx, spaceID, "repo", "crowbar")

	require.NoError(t, err)
	assert.Equal(t, trace.ID("trace-9"), w.extensions.calls[0].call.TraceID)
}

func TestRename_OwnedFolderIsHandedToTheOwner(t *testing.T) {
	w := renameWorld()

	err := structure.NewRenamer(w.repo, w.extensions, w.extensions, w.extensions).Rename(context.Background(), spaceID, "repo", "crowbar")

	require.NoError(t, err)
	require.Len(t, w.extensions.calls, 1)
	call := w.extensions.calls[0]
	assert.Equal(t, gitOwner, call.owner)
	assert.Equal(t, renameAction, call.action)
	assert.Equal(t, event.UserOrigin(), call.origin)
	assert.Equal(t, "repo", call.call.FolderID)
	assert.Equal(t, shape.FolderKey("repo:/r"), call.call.FolderKey)
	assert.Equal(t, map[string]any{"name": "crowbar"}, mustJSON(t, call.values))
	assert.Empty(t, w.repo.trace)
}
