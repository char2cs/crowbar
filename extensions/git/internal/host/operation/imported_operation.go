package operation

import (
	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

const finishedMessage = "operation already finished"

type importedOperation struct {
	imports  Imports
	handle   witoperations.Operation
	id       string
	finished bool
}

func (o *importedOperation) Identifier() string {
	return o.id
}

func (o *importedOperation) SaveState(state string) {
	if o.finished {
		return
	}
	o.imports.SaveState(o.handle, types.JSON(state))
}

func (o *importedOperation) Progress(
	percent *uint8,
	text string,
) {
	if o.finished {
		return
	}
	o.imports.Progress(o.handle, host.Some(percent), text)
}

func (o *importedOperation) IsCancelled() bool {
	if o.finished {
		return false
	}
	return o.imports.Cancelled(o.handle)
}

func (o *importedOperation) Succeed(note string) error {
	if note == "" {
		return o.finish(witoperations.OutcomeSucceeded(cm.None[string]()))
	}
	return o.finish(witoperations.OutcomeSucceeded(cm.Some(note)))
}

func (o *importedOperation) Fail(reason string) error {
	return o.finish(witoperations.OutcomeFailed(reason))
}

func (o *importedOperation) finish(outcome witoperations.Outcome) error {
	if o.finished {
		return problem.Invalid(finishedMessage)
	}
	o.finished = true
	result := o.imports.Finish(o.handle, outcome)
	o.imports.Drop(o.handle)
	return host.Unit(o.imports.Release, result)
}
