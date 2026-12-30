package row_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefusals(t *testing.T) {
	cases := map[string]struct {
		err  error
		code problem.Code
		text string
	}{
		"cycle":          {row.Cycle("move"), problem.TreeCycle, "A row can't be moved inside itself"},
		"not container":  {row.NotContainer("move"), problem.TreeNotAContainer, "That row can't hold this one"},
		"cross owner":    {row.CrossOwner("move"), problem.TreeCrossContext, "This row can't be moved there."},
		"subtree":        {row.SubtreeWorking("move"), problem.TreeSubtreeWorking, "A chat in here is still working; stop it first"},
		"name required":  {row.NameRequired("move"), problem.InvalidArgument, "A folder needs a name"},
		"exists":         {row.Exists("move"), problem.IDConflict, "the row is already placed"},
		"missing":        {row.Missing("move"), problem.NotFound, "no such row"},
		"stale":          {row.Stale("move"), problem.InvalidArgument, "stale"},
		"path held":      {row.PathHeld("move"), problem.Conflict, "a folder that holds threads keeps its path"},
		"for thread":     {row.ForThreadOnce("move"), problem.Conflict, "for-thread is written once"},
		"owner only":     {row.OwnerOnly("move"), problem.Forbidden, "only its owner changes this row"},
		"not ready":      {row.NotReady("move"), problem.Conflict, "only a ready folder is detached when its path is gone"},
		"key taken":      {row.KeyTaken("move"), problem.IDConflict, "the owner already has a folder with this key"},
		"fixed":          {row.Fixed("move"), problem.Forbidden, "This row is fixed; it can't be renamed or moved."},
		"removing":       {row.Removing("move"), problem.Conflict, "This row is being removed."},
		"arrived":        {row.Arrived("move"), problem.Conflict, "A chat arrived in this row while it was being removed"},
		"invalid custom": {row.Invalid("move", "bad"), problem.InvalidArgument, "bad"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			require.Error(t, tc.err)
			assert.Contains(t, tc.err.Error(), "folder: move: ")
			assert.Equal(t, tc.code, problem.CodeOf(tc.err))
			assert.Contains(t, tc.err.Error(), tc.text)
		})
	}
}
