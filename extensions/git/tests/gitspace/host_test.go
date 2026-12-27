package gitspace_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestAMissingFolderCannotBeMoved(t *testing.T) {
	r := gitspace.New(t)
	if err := r.Deps().Folders.Reparent(planner.Space, "missing", r.RepoKey()); err == nil {
		t.Fatal("a missing folder moved")
	}
}
