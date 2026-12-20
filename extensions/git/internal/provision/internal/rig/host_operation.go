package rig

import (
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
)

type hostOperation struct {
	operation *domainoperation.Operation
}

func (o hostOperation) SaveState(state string) {
	o.operation.SaveState(state)
}

func (o hostOperation) Succeed() error {
	return o.operation.Finish(domainoperation.Outcome{Succeeded: true})
}

func (o hostOperation) Fail(reason string) error {
	return o.operation.Finish(domainoperation.Outcome{Text: reason})
}
