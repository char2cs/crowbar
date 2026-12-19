package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder/refusal"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefusals(t *testing.T) {
	cases := map[string]struct {
		err  error
		code problem.Code
		text string
	}{
		"cycle":          {refusal.Cycle("move"), problem.TreeCycle, "A row can't be moved inside itself"},
		"not container":  {refusal.NotContainer("move"), problem.TreeNotAContainer, "That row can't hold this one"},
		"cross owner":    {refusal.CrossOwner("move"), problem.TreeCrossContext, "This row can't be moved there."},
		"subtree":        {refusal.SubtreeWorking("move"), problem.TreeSubtreeWorking, "A chat in here is still working; stop it first"},
		"name required":  {refusal.NameRequired("move"), problem.InvalidArgument, "A folder needs a name"},
		"exists":         {refusal.Exists("move"), problem.IDConflict, "the row is already placed"},
		"missing":        {refusal.Missing("move"), problem.NotFound, "no such row"},
		"stale":          {refusal.Stale("move"), problem.InvalidArgument, "stale"},
		"path held":      {refusal.PathHeld("move"), problem.Conflict, "a folder that holds threads keeps its path"},
		"for thread":     {refusal.ForThreadOnce("move"), problem.Conflict, "for-thread is written once"},
		"owner only":     {refusal.OwnerOnly("move"), problem.Forbidden, "only its owner changes this row"},
		"not ready":      {refusal.NotReady("move"), problem.Conflict, "only a ready folder is detached when its path is gone"},
		"key taken":      {refusal.KeyTaken("move"), problem.IDConflict, "the owner already has a folder with this key"},
		"invalid custom": {refusal.Invalid("move", "bad"), problem.InvalidArgument, "bad"},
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
