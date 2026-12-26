package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
)

type starter struct {
	Source Source
}

func (o starter) Start(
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

func New(
	source Source,
) port.Operations {
	return starter{
		Source: source,
	}
}
