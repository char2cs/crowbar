package structure_test

import (
	"context"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	opID = "op-1"
)

type spaceWorld struct {
	log        []string
	folders    []domainfolder.Folder
	records    []agent.Thread
	owners     []structure.SpaceOwner
	removeErrs map[string]error
	stopErr    error
	deleteErrs map[string]error
	listErr    error
	treeErr    error
	startErr   error
	storeErr   error
	finishErr  error
	failErr    error
	forgetErr  error
	recordErr  error

	specs    []operation.Spec
	intents  []operation.Intent
	failed   []error
	removals []structure.SpaceRemoval
	actions  []structure.SpaceAction
	actErr   error
}

type spaceOperations struct{ world *spaceWorld }

func (o spaceOperations) Start(
	_ context.Context,
	spec operation.Spec,
) (
	domainoperation.Operation,
	error,
) {
	o.world.specs = append(o.world.specs, spec)
	return domainoperation.Operation{
		ID:      opID,
		Kind:    spec.Kind,
		Space:   spec.Subject.Space,
		Origin:  spec.Origin,
		State:   domainoperation.Running,
		Attempt: 1,
	}, o.world.startErr
}

func (o spaceOperations) Finish(
	_ context.Context,
	_ string,
) (
	domainoperation.Operation,
	error,
) {
	o.world.log = append(o.world.log, "finish")
	return domainoperation.Operation{}, o.world.finishErr
}

func (o spaceOperations) Fail(
	_ context.Context,
	_ string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	o.world.failed = append(o.world.failed, cause)
	return domainoperation.Operation{}, o.world.failErr
}

func (w *spaceWorld) Store(
	_ context.Context,
	_ string,
	intent operation.Intent,
) error {
	w.intents = append(w.intents, intent)
	return w.storeErr
}

func (w *spaceWorld) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: tree.Load(spaceID, w.folders, nil)}, w.treeErr
}

func (w *spaceWorld) Forget(
	context.Context,
	string,
) error {
	w.log = append(w.log, "forget")
	return w.forgetErr
}

func (w *spaceWorld) List(
	context.Context,
	string,
) (
	[]agent.Thread,
	error,
) {
	return w.records, w.listErr
}

func (w *spaceWorld) Stop(
	_ context.Context,
	id string,
) error {
	w.log = append(w.log, "stop:"+id)
	return w.stopErr
}

func (w *spaceWorld) Delete(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	w.log = append(w.log, "delete:"+id)
	return []string{id}, w.deleteErrs[id]
}

type spaceRecords struct{ world *spaceWorld }

func (r spaceRecords) Delete(
	_ context.Context,
	_ string,
) error {
	r.world.log = append(r.world.log, "record")
	return r.world.recordErr
}

func (w *spaceWorld) Owners() []structure.SpaceOwner {
	return w.owners
}

func (w *spaceWorld) Remove(
	_ context.Context,
	removal structure.SpaceRemoval,
) error {
	w.removals = append(w.removals, removal)
	w.log = append(w.log, "remove:"+removal.Owner.String()+":"+removal.Folder.ID)
	if err := w.removeErrs[removal.Owner.String()]; err != nil {
		return err
	}
	w.folders = slices.DeleteFunc(w.folders, func(held domainfolder.Folder) bool {
		return held.ID == removal.Folder.ID
	})
	return nil
}

func (w *spaceWorld) Act(
	_ context.Context,
	action structure.SpaceAction,
) error {
	w.actions = append(w.actions, action)
	w.log = append(w.log, "act:"+action.Action+":"+action.Folder.ID)
	return w.actErr
}

func (w *spaceWorld) space() *structure.Space {
	return structure.NewSpace(spaceOperations{world: w}, spaceOperations{world: w}, w, w, w, w, spaceRecords{world: w})
}

func (w *spaceWorld) task() owned.Task {
	return owned.Task{
		Operation: domainoperation.Operation{ID: opID, Kind: structure.SpaceDeleteKind, Space: spaceID, Origin: origin.User()},
		Key:       "op-1/attempt-1",
		Consent:   consent.KeepWorkAtRisk,
	}
}

func spaceOwned(
	owner extension.ID,
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.ExtensionOwner(owner),
		"",
	)
}

func removingOwner(
	id extension.ID,
) structure.SpaceOwner {
	return structure.SpaceOwner{ID: id, Name: id.String(), Enabled: true, Removes: true}
}

func recordsOnlyOwner(
	id extension.ID,
) structure.SpaceOwner {
	return structure.SpaceOwner{ID: id, Name: id.String(), Enabled: true}
}

func newSpaceWorld(
	owners []structure.SpaceOwner,
	folders ...domainfolder.Folder,
) *spaceWorld {
	return &spaceWorld{
		owners:     owners,
		folders:    folders,
		removeErrs: map[string]error{},
		deleteErrs: map[string]error{},
	}
}

func threadFixture(
	id string,
	state string,
) agent.Thread {
	return agent.Thread{ID: id, SpaceID: spaceID, State: state}
}

func assertLog(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("log = %v, want %v", got, want)
	}
}

func notFound() error {
	return problem.New(problem.NotFound, "gone")
}

var (
	_ reconcile.RetryRunner  = (*structure.FolderRetry)(nil)
	_ reconcile.StoredRunner = (*structure.Space)(nil)
)
