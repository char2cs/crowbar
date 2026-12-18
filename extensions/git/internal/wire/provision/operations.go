package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
)

type operations struct {
	starter Starter
}

func (o operations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation port.Operation,
	err error,
) {
	started, err := o.starter.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{started: started}, nil
}
