package change_test

import (
	"strings"
	"testing"

	changes "github.com/char2cs/crowbar/extensions/git/internal/changes"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestStatusActionReadsTheOwnedFolderBeforeTheCallFolder(t *testing.T) {
	cases := []struct {
		name string
		call guest.Call
		want string
	}{
		{name: "call folder", call: guest.Call{FolderKey: childKey}, want: childName},
		{name: "owned folder", call: guest.Call{FolderKey: "ignored", OwnedFolder: repoKey}, want: parentName},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireBranch(t, c.call, c.want) })
	}
}

func requireBranch(
	t *testing.T,
	call guest.Call,
	want string,
) {
	t.Helper()
	w := newWorld()
	w.snap.Branch = want
	call.SpaceID = space
	result, err := w.service().Actions()[changes.ActionStatus](call, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.Value, `{"branch":"`+want+`"`) {
		t.Fatalf("value = %s", result.Value)
	}
}

func TestStatusActionRefusesARowWithoutAWorktree(t *testing.T) {
	_, err := newWorld().service().Actions()[changes.ActionStatus](guest.Call{SpaceID: space, FolderKey: holderKey}, "")
	if guest.AsError(err).Kind != guest.KindRefused {
		t.Fatalf("err = %v", err)
	}
}
