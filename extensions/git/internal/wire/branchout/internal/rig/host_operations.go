package rig

import (
	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"go.bytecodealliance.org/cm"
)

type hostOperations struct {
	host *fake.Host
}

func (h hostOperations) Start(
	kind string,
	label string,
	key *string,
	thread *string,
) (
	operation *hostoperation.Operation,
	err error,
) {
	return hostoperation.New(h.imports()).Start(kind, label, key, thread)
}

func (h hostOperations) imports() hostoperation.Imports {
	return hostoperation.Imports{
		Start: func(
			kind string,
			label string,
			key cm.Option[types.FolderKey],
			thread cm.Option[string],
		) StartResult {
			var folderKey *string
			if held := key.Some(); held != nil {
				text := string(*held)
				folderKey = &text
			}
			if _, err := h.host.Operations.Start(kind, label, folderKey, thread.Some()); err != nil {
				return cm.Err[StartResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[StartResult](witoperations.Operation(len(h.host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.started(handle).ID()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) UnitResult {
			if err := h.started(handle).Finish(OutcomeOf(outcome)); err != nil {
				return cm.Err[UnitResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[UnitResult](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	}
}

func (h hostOperations) started(handle witoperations.Operation) *fake.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func OutcomeOf(outcome witoperations.Outcome) fake.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return fake.Outcome{Text: *failed}
	}
	return fake.Outcome{Succeeded: true}
}
