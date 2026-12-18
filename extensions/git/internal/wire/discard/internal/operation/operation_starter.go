package operation

import "github.com/char2cs/crowbar/extensions/git/internal/discard"

type OperationStarter struct {
	Source Operations
}

func (o OperationStarter) Start(
	kind string,
	label string,
	folder string,
) (
	started discard.Operation,
	err error,
) {
	handle, err := o.Source.Start(kind, label, &folder, nil)
	if err != nil {
		return nil, err
	}
	return startedOperation{started: handle}, nil
}
