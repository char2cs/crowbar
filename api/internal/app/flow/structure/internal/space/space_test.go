package space_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	spaceID    = "s1"
	gitOwner   = extension.ID("git")
	otherOwner = extension.ID("other")
	opID       = "op-1"
)

var errBoom = errors.New("boom")

type spaceWorld struct {
	log        []string
	folders    []domainfolder.Folder
	records    []agent.Thread
	owners     []owned.Owner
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

	specs    []fact.Spec
	intents  []fact.Intent
	failed   []error
	removals []owned.Removal
	actions  []owned.Action
	actErr   error
}

type spaceOperations struct{ world *spaceWorld }

func (o spaceOperations) Start(
	_ context.Context,
	spec fact.Spec,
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

func (o spaceOperations) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	o.world.log = append(o.world.log, "cancel")
	return domainoperation.Operation{ID: id}, nil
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
	intent fact.Intent,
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

func (w *spaceWorld) Owners() []owned.Owner {
	return w.owners
}

func (w *spaceWorld) Remove(
	_ context.Context,
	removal owned.Removal,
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
	action owned.Action,
) error {
	w.actions = append(w.actions, action)
	w.log = append(w.log, "act:"+action.Action+":"+action.Folder.ID)
	return w.actErr
}

func (w *spaceWorld) space() space.Remover {
	return space.New(spaceOperations{world: w}, spaceOperations{world: w}, w, w, w, w, w, spaceRecords{world: w})
}

func (w *spaceWorld) task() owned.Task {
	return owned.Task{
		Operation: domainoperation.Operation{ID: opID, Kind: space.DeleteKind, Space: spaceID, Origin: event.UserOrigin()},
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
) owned.Owner {
	return owned.Owner{ID: id, Name: id.String(), Enabled: true, Removes: true}
}

func recordsOnlyOwner(
	id extension.ID,
) owned.Owner {
	return owned.Owner{ID: id, Name: id.String(), Enabled: true}
}

func newSpaceWorld(
	owners []owned.Owner,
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

var _ reconcile.StoredRunner = space.Remover(nil)

func user(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.UserOwner(),
		"",
	)
}
