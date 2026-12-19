package testutil

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const (
	WorktreeKey   = "repo:/work/app/wt:/work/app-wt"
	RepoFolderKey = "repo:/work/app"
	BranchFolder  = "repo:/work/app/branch:feature"
)

func Invoke(
	t *testing.T,
	r *rig,
	id string,
	call invocation.Call,
) error {
	t.Helper()
	route, found := r.Service.Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	_, err := route(call, "")
	return err
}
