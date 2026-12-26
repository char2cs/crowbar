package checkout_test

import (
	"reflect"
	"testing"

	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

type recordingStarts struct {
	repo   string
	parent checkout.Parent
}

func (s *recordingStarts) ParentStart(
	repo string,
	parent checkout.Parent,
) string {
	s.repo = repo
	s.parent = parent
	return "start-sha"
}

func TestParentStartsTranslateTheParent(t *testing.T) {
	starts := &recordingStarts{}
	deps := wire.NewDeps(wire.Ports{ParentStarts: starts})
	got := deps.ParentStarts.ParentStart("/r", lineage.Parent{Branch: "dev", Worktree: "/work/wt"})
	want := []any{"start-sha", "/r", checkout.Parent{Branch: "dev", Worktree: "/work/wt"}}
	if !reflect.DeepEqual([]any{got, starts.repo, starts.parent}, want) {
		t.Fatalf("got %q repo %q parent %+v", got, starts.repo, starts.parent)
	}
}
