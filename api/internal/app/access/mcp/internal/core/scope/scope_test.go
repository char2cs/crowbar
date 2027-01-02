package scope_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/scope"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestScope_SeesTheCallersSubtree(t *testing.T) {
	mine := folder.Restore(folder.Folder{ID: "mine", Space: "s", Parent: "root"}, folder.UserOwner(), "")
	below := folder.Restore(folder.Folder{ID: "below", Space: "s", Parent: "mine"}, folder.UserOwner(), "")
	root := folder.Restore(folder.Folder{ID: "root", Space: "s"}, folder.UserOwner(), "")
	layout := tree.Load("s", []folder.Folder{root, mine, below}, map[thread.ID]folder.Placement{
		"self":  {Folder: "mine"},
		"child": {Folder: "mine", ParentThread: "self"},
		"above": {Folder: "mine"},
	})

	held := scope.New(layout, caller.Caller{ThreadID: "self", Folder: mine})

	assert.True(t, held.Sees("below"))
	assert.False(t, held.Sees("root"))
	assert.True(t, held.HangsBelowCaller("child"))
	assert.False(t, held.HangsBelowCaller("above"))
	assert.Equal(t, "mine", held.CallerFolder().ID)
	assert.Len(t, held.Visible(), 2)
}
