package gitspace_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
)

func TestTheRigsGitReachesItsOrigin(t *testing.T) {
	r := gitspace.New(t)
	_, path := r.AddBranch()
	if err := r.Deps().Git.Fetch(path, gitspace.Branch); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if err := r.Deps().Git.Fetch(path, "nowhere"); err == nil {
		t.Fatal("a branch the origin does not have was fetched")
	}
}
