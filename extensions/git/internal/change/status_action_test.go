package change_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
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

const threadID = "thread-1"

type titles struct {
	world *world
}

func (l titles) Get(id string) (
	found state.Thread,
	err error,
) {
	if err = l.world.faults["title"]; err != nil {
		return state.Thread{}, err
	}
	return state.Thread{ID: id, Title: "title of " + id}, nil
}

type titleCase struct {
	name  string
	call  invocation.Call
	fault error
	want  string
	warns int
}

func (tc titleCase) run(t *testing.T) {
	w := newWorld()
	w.faults["title"] = tc.fault
	tc.call.SpaceID, tc.call.FolderKey = space, childKey
	result, err := w.service().Actions()[change.ActionStatus](tc.call, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := `"title":"` + tc.want + `"`; !strings.Contains(result.Value, want) {
		t.Fatalf("value = %s, want %s", result.Value, want)
	}
	if len(w.warns) != tc.warns {
		t.Fatalf("warnings = %v, want %d", w.warns, tc.warns)
	}
}

func TestStatusActionNamesTheThreadThatAsks(t *testing.T) {
	cases := []titleCase{
		{name: "a thread", call: invocation.Call{ThreadID: threadID}, want: "title of thread-1"},
		{name: "a folder"},
		{name: "a thread that cannot be read", call: invocation.Call{ThreadID: threadID}, fault: errors.New("gone"), warns: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
