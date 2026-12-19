package folder_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/fixture/codecfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

func TestSetStateRewritesOnlyTheState(t *testing.T) {
	port, host := rootfix.NewPort(t)
	_, err := port.Upsert(rootfix.RepoSpec("s1", "wt:/b"), nil)
	rootfix.RequireNoError(t, err)
	rootfix.RequireNoError(t, port.SetState("s1", "wt:/b", spec.State{Phase: spec.PhaseBusy, Detail: "Merging"}))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	want := domainfolder.FolderState{Phase: domainfolder.PhaseBusy, Detail: "Merging"}
	if stored.Spec.State != want || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
	if stored.Spec.Style.Label != "wt:/b" {
		t.Fatalf("style = %+v", stored.Spec.Style)
	}
}

func TestMoveRewritesOnlyTheParent(t *testing.T) {
	port, host := rootfix.NewPort(t)
	_, err := port.Upsert(rootfix.RepoSpec("s1", "wt:/b"), nil)
	rootfix.RequireNoError(t, err)
	rootfix.RequireNoError(t, port.Move("s1", "wt:/b", "repo:/a"))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	if !reflect.DeepEqual(stored.Spec.Parent, codecfix.Text("repo:/a")) || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
}

type reviseCase struct {
	name   string
	revise func(port *folder.Port) error
}

func (c reviseCase) runConflict(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	imports := rootfix.TableOver(host.Folders)
	list := imports.List
	imports.List = func(spaceID string) rootfix.ListResult {
		listed := list(spaceID)
		other := domainfolder.FolderSpec{SpaceID: spaceID, Key: "wt:/b", Style: domainfolder.Style{Label: "other"}}
		_, err := host.Folders.Upsert(other, nil)
		rootfix.RequireNoError(t, err)
		return listed
	}
	_, err := host.Folders.Upsert(domainfolder.FolderSpec{SpaceID: "s1", Key: "wt:/b"}, nil)
	rootfix.RequireNoError(t, err)
	requireRevision(t, c.revise(folder.New(imports)), 2)
}

func (c reviseCase) runUnknownKey(t *testing.T) {
	port, _ := rootfix.NewPort(t)
	requireKind(t, c.revise(port), problem.KindNotFound)
}

func (c reviseCase) runListFailure(t *testing.T) {
	port, host := rootfix.NewPort(t)
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, c.revise(port), problem.KindUnavailable)
}

func TestRevisionsRefuseWithoutRetrying(t *testing.T) {
	cases := []reviseCase{
		{name: "set state", revise: func(port *folder.Port) error {
			return port.SetState("s1", "wt:/b", spec.State{Phase: spec.PhaseReady})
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
