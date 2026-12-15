package operation

import (
	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

const finishedMessage = "operation already finished"

type Operation struct {
	imports  Imports
	handle   witoperations.Operation
	id       string
	finished bool
}

func (o *Operation) ID() string {
	return o.id
}

func (o *Operation) SaveState(state string) {
	if o.finished {
		return
	}
	o.imports.SaveState(o.handle, types.JSON(state))
}

func (o *Operation) Progress(
	percent *uint8,
	text string,
) {
	if o.finished {
		return
	}
	o.imports.Progress(o.handle, optionalPercent(percent), text)
}

func (o *Operation) Cancelled() bool {
	if o.finished {
		return false
	}
	return o.imports.Cancelled(o.handle)
}

func (o *Operation) Succeed(note string) error {
	if note == "" {
		return o.finish(witoperations.OutcomeSucceeded(cm.None[string]()))
	}
	return o.finish(witoperations.OutcomeSucceeded(cm.Some(note)))
}

func (o *Operation) Fail(reason string) error {
	return o.finish(witoperations.OutcomeFailed(reason))
}

func (o *Operation) finish(outcome witoperations.Outcome) error {
	if o.finished {
		return guest.Invalid(finishedMessage)
	}
	o.finished = true
	result := o.imports.Finish(o.handle, outcome)
	o.imports.Drop(o.handle)
	return lift.Unit(result)
}

func optionalPercent(percent *uint8) cm.Option[uint8] {
	if percent == nil {
		return cm.None[uint8]()
	}
	return cm.Some(*percent)
}
