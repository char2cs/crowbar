package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
)

type Operations struct {
	Starter Starter
}

func (o Operations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation work.Operation,
	err error,
) {
	started, err := o.Starter.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{started: started}, nil
}
