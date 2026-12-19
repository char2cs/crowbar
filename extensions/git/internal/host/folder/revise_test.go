package folder_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func TestSetStateRewritesOnlyTheState(t *testing.T) {
	port, host := newPort(t)
	_, err := port.Upsert(repoSpec("s1", "wt:/b"), nil)
	requireNoError(t, err)
	requireNoError(t, port.SetState("s1", "wt:/b", folder.State{Phase: folder.PhaseBusy, Detail: "Merging"}))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	want := fakefolder.FolderState{Phase: fakefolder.PhaseBusy, Detail: "Merging"}
	if stored.Spec.State != want || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
	if stored.Spec.Style.Label != "wt:/b" {
		t.Fatalf("style = %+v", stored.Spec.Style)
	}
}

func TestMoveRewritesOnlyTheParent(t *testing.T) {
	port, host := newPort(t)
	_, err := port.Upsert(repoSpec("s1", "wt:/b"), nil)
	requireNoError(t, err)
	requireNoError(t, port.Move("s1", "wt:/b", "repo:/a"))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	if !reflect.DeepEqual(stored.Spec.Parent, text("repo:/a")) || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
}

type reviseCase struct {
	name   string
	revise func(port *folder.Port) error
}

func (c reviseCase) runConflict(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	imports := tableOver(host.Folders)
	list := imports.List
	imports.List = func(spaceID string) listResult {
		listed := list(spaceID)
		other := fakefolder.FolderSpec{SpaceID: spaceID, Key: "wt:/b", Style: fakefolder.Style{Label: "other"}}
		_, err := host.Folders.Upsert(other, nil)
		requireNoError(t, err)
		return listed
	}
	_, err := host.Folders.Upsert(fakefolder.FolderSpec{SpaceID: "s1", Key: "wt:/b"}, nil)
	requireNoError(t, err)
	requireRevision(t, c.revise(folder.New(imports)), 2)
}

func (c reviseCase) runUnknownKey(t *testing.T) {
	port, _ := newPort(t)
	requireKind(t, c.revise(port), guest.KindNotFound)
}

func (c reviseCase) runListFailure(t *testing.T) {
	port, host := newPort(t)
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, c.revise(port), guest.KindUnavailable)
}

func TestRevisionsRefuseWithoutRetrying(t *testing.T) {
	cases := []reviseCase{
		{name: "set state", revise: func(port *folder.Port) error {
			return port.SetState("s1", "wt:/b", folder.State{Phase: folder.PhaseReady})
		}},
		{name: "move", revise: func(port *folder.Port) error {
			return port.Move("s1", "wt:/b", "repo:/a")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name+" returns a conflict when another writer won", tc.runConflict)
		t.Run(tc.name+" refuses an unknown key", tc.runUnknownKey)
		t.Run(tc.name+" returns a list failure", tc.runListFailure)
	}
}
