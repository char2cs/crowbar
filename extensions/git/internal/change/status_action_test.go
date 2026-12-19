package change_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestStatusActionReadsTheOwnedFolderBeforeTheCallFolder(t *testing.T) {
	cases := []struct {
		name string
		call invocation.Call
		want string
	}{
		{name: "call folder", call: invocation.Call{FolderKey: childKey}, want: childName},
		{name: "owned folder", call: invocation.Call{FolderKey: "ignored", OwnedFolder: repoKey}, want: parentName},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireBranch(t, c.call, c.want) })
	}
}

func requireBranch(
	t *testing.T,
	call invocation.Call,
	want string,
) {
	t.Helper()
	w := newWorld()
	w.snap.Branch = want
	call.SpaceID = space
	result, err := w.service().Actions()[change.ActionStatus](call, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.Value, `{"branch":"`+want+`"`) {
		t.Fatalf("value = %s", result.Value)
	}
}

func TestStatusActionRefusesARowWithoutAWorktree(t *testing.T) {
	_, err := newWorld().service().Actions()[change.ActionStatus](invocation.Call{SpaceID: space, FolderKey: holderKey}, "")
	if problem.AsError(err).Kind != problem.KindRefused {
		t.Fatalf("err = %v", err)
	}
}
