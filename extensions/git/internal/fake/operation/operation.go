package operation

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

const finishedOperation = "operation already finished"

type Operation struct {
	faults    *fault.Faults
	id        string
	kind      string
	label     string
	folder    *string
	thread    *string
	state     *string
	updates   []ProgressUpdate
	outcome   *Outcome
	cancelled bool
}

func (o *Operation) ID() string {
	return o.id
}

func (o *Operation) Kind() string {
	return o.kind
}

func (o *Operation) Label() string {
	return o.label
}

func (o *Operation) Folder() *string {
	return o.folder
}

func (o *Operation) Thread() *string {
	return o.thread
}

func (o *Operation) SaveState(state string) {
	o.state = &state
}

func (o *Operation) SavedState() (
	state string,
	saved bool,
) {
	if o.state == nil {
		return "", false
	}
	return *o.state, true
}

func (o *Operation) Progress(
	percent *uint8,
	text string,
) {
	o.updates = append(o.updates, ProgressUpdate{Percent: percent, Text: text})
}

func (o *Operation) Updates() []ProgressUpdate {
	return slices.Clone(o.updates)
}

func (o *Operation) Cancel() {
	o.cancelled = true
}

func (o *Operation) Cancelled() bool {
	return o.cancelled
}

func (o *Operation) Finish(outcome Outcome) error {
	if err := o.faults.Trip(fault.CallOperationFinish); err != nil {
		return err
	}
	if o.outcome != nil {
		return fault.NewError(fault.KindInvalid, finishedOperation)
	}
	o.outcome = &outcome
	return nil
}

func (o *Operation) Result() (
	outcome Outcome,
	finished bool,
) {
	if o.outcome == nil {
		return Outcome{}, false
	}
	return *o.outcome, true
}
