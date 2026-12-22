package provisionhost

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
)

type Operations struct {
	Host *fake.Host
}

func (o Operations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation port.Operation,
	err error,
) {
	started, err := o.Host.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return Operation{Started: started}, nil
}
