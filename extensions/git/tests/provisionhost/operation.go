package provisionhost

import (
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
)

type Operation struct {
	Started *domainoperation.Operation
}

func (o Operation) SaveState(state string) {
	o.Started.SaveState(state)
}

func (o Operation) Succeed() error {
	return o.Started.Finish(domainoperation.Outcome{Succeeded: true})
}

func (o Operation) Fail(reason string) error {
	return o.Started.Finish(domainoperation.Outcome{Text: reason})
}
