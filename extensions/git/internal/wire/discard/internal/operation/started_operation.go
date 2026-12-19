package operation

import (
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type startedOperation struct {
	started *hostoperation.Operation
}

func (o startedOperation) SaveState(state string) {
	o.started.SaveState(state)
}

func (o startedOperation) Finish(failure error) error {
	if failure != nil {
		return o.started.Fail(failure.Error())
	}
	return o.started.Succeed("")
}
