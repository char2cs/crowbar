package operation

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

const operationIDPrefix = "operation-"

type Operations struct {
	faults  *fault.Faults
	started []*Operation
}

func NewOperations(faults *fault.Faults) *Operations {
	return &Operations{faults: faults}
}

func (o *Operations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation *Operation,
	err error,
) {
	if err = o.faults.Trip(fault.CallOperationsStart); err != nil {
		return nil, err
	}
	operation = &Operation{
		faults: o.faults,
		id:     fmt.Sprintf("%s%d", operationIDPrefix, len(o.started)+1),
		kind:   kind,
		label:  label,
		folder: folder,
		thread: thread,
	}
	o.started = append(o.started, operation)
	return operation, nil
}

func (o *Operations) Started() []*Operation {
	return slices.Clone(o.started)
}
