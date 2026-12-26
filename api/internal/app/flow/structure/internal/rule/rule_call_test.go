package rule_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestFolderCallNamesTheFolderAndTheTrace(t *testing.T) {
	stored := domainfolder.Folder{ID: "repo", OwnerKey: "repo:/r"}

	call := rule.FolderCall(trace.WithID(context.Background(), "trace-9"), space.Space{ID: spaceID, Root: "/space"}, stored)

	assert.Equal(t, spaceID, call.SpaceID)
	assert.Equal(t, "/space", call.SpaceRoot)
	assert.Equal(t, "repo", call.FolderID)
	assert.Equal(t, shape.FolderKey("repo:/r"), call.FolderKey)
	assert.Equal(t, trace.ID("trace-9"), call.TraceID)
}
