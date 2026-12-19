package operation

import (
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type hostOperation struct {
	started *hostoperation.Operation
}

func (o hostOperation) SaveState(state string) {
	o.started.SaveState(state)
}

func (o hostOperation) Succeed() error {
	return o.started.Succeed("")
}

func (o hostOperation) Fail(reason string) error {
	return o.started.Fail(reason)
}
