package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
)

type OperationStarter struct {
	Source Operations
}

func (o OperationStarter) Start(
	kind string,
	label string,
	folder string,
) (
	started port.Operation,
	err error,
) {
	handle, err := o.Source.Start(kind, label, &folder, nil)
	if err != nil {
		return nil, err
	}
	return startedOperation{started: handle}, nil
}
