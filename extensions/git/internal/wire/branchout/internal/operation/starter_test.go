package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainoperation "github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
)

const threadID = "thread-1"

func TestStarterStartsAnOperationOnTheFolderAndThread(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	key, thread := "repo:/r", threadID
	started, err := operation.New(hostSource{host: host}).Start("git.kind", "Working", &key, &thread)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	recorded := host.Operations.Started()
	if len(recorded) != 1 {
		t.Fatalf("started = %d, want 1", len(recorded))
	}
	if got := [3]string{recorded[0].Kind(), recorded[0].Label(), *recorded[0].Folder()}; got != [3]string{"git.kind", "Working", key} {
		t.Fatalf("started = %v", got)
	}
	if *recorded[0].Thread() != thread {
		t.Fatalf("thread = %q, want %q", *recorded[0].Thread(), thread)
	}
	if err = started.Succeed(); err != nil {
		t.Fatalf("Succeed: %v", err)
	}
}

func TestStarterReportsAHostFailure(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindFailed, "boom"), 1)
	started, err := operation.New(hostSource{host: host}).Start("git.kind", "Working", nil, nil)
	if err == nil || started != nil {
		t.Fatalf("Start = %v, %v, want a failure and no operation", started, err)
	}
}

type hostSource struct {
	host *fake.Host
}

func (h hostSource) Start(
	kind string,
	label string,
	key *string,
	thread *string,
) (
	started hostoperation.Operation,
	err error,
) {
	return hostoperation.New(h.imports()).Start(kind, label, key, thread)
}

func (h hostSource) imports() hostoperation.Imports {
	return hostoperation.Imports{
		Release: handover.Free,
		Start: func(
			kind string,
			label string,
			key cm.Option[types.FolderKey],
			thread cm.Option[string],
		) cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error] {
			var folderKey *string
			if held := key.Some(); held != nil {
				text := string(*held)
				folderKey = &text
			}
			if _, err := h.host.Operations.Start(kind, label, folderKey, thread.Some()); err != nil {
				return cm.Err[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](types.ErrorFailed(err.Error()))
			}
			return cm.OK[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](witoperations.Operation(len(h.host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.at(handle).ID()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) cm.Result[types.Error, struct{}, types.Error] {
			if err := h.at(handle).Finish(outcomeOf(outcome)); err != nil {
				return cm.Err[cm.Result[types.Error, struct{}, types.Error]](types.ErrorFailed(err.Error()))
			}
			return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	}
}

func (h hostSource) at(handle witoperations.Operation) *domainoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func outcomeOf(outcome witoperations.Outcome) domainoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return domainoperation.Outcome{Text: *failed}
	}
	return domainoperation.Outcome{Succeeded: true}
}
