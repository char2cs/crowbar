package gitspace_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestARigHoldsARealBranchTheHostKnows(t *testing.T) {
	r := gitspace.New(t)
	key, path := r.AddBranch()
	r.SeedThread(key)
	held, found := r.Host.Folders.Find(planner.Space, key)
	if !found || *held.Spec.Path != path {
		t.Fatalf("folder = %+v, %v", held, found)
	}
	thread, err := r.Deps().Threads.Get(gitspace.Thread)
	if err != nil || thread.Owned != key {
		t.Fatalf("thread = %+v, %v", thread, err)
	}
}
