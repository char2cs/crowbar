package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/operation"
)

type adapter struct {
	Starter Starter
}

func (o adapter) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation operation.Operation,
	err error,
) {
	started, err := o.Starter.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{started: started}, nil
}

func New(
	starter Starter,
) operation.Operations {
	return adapter{
		Starter: starter,
	}
}
