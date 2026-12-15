package discard

import "github.com/char2cs/crowbar/extensions/git/internal/discard"

type operationStarter struct {
	source Operations
}

func (o operationStarter) Start(
	kind string,
	label string,
	folder string,
) (
	started discard.Operation,
	err error,
) {
	handle, err := o.source.Start(kind, label, &folder, nil)
	if err != nil {
		return nil, err
	}
	return startedOperation{started: handle}, nil
}
