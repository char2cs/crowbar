package host

import (
	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type Operations struct {
	Host *fake.Host
}

func (h Operations) Start(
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

func (h Operations) imports() hostoperation.Imports {
	return hostoperation.Imports{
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
			if _, err := h.Host.Operations.Start(kind, label, folderKey, thread.Some()); err != nil {
				return cm.Err[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](types.ErrorFailed(err.Error()))
			}
			return cm.OK[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](witoperations.Operation(len(h.Host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.started(handle).ID()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) cm.Result[types.Error, struct{}, types.Error] {
			if err := h.started(handle).Finish(outcomeOf(outcome)); err != nil {
				return cm.Err[cm.Result[types.Error, struct{}, types.Error]](types.ErrorFailed(err.Error()))
			}
			return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	}
}

func (h Operations) started(handle witoperations.Operation) *domainoperation.Operation {
	return h.Host.Operations.Started()[int(handle)-1]
}

func outcomeOf(outcome witoperations.Outcome) domainoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return domainoperation.Outcome{Text: *failed}
	}
	return domainoperation.Outcome{Succeeded: true}
}
