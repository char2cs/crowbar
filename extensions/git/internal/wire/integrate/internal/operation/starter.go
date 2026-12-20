package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

type starter struct {
	Operations Source
}

func (s starter) Start(
	kind string,
	label string,
	folder string,
) (
	operation port.Operation,
	err error,
) {
	started, err := s.Operations.Start(kind, label, &folder, nil)
	if err != nil {
		return nil, err
	}
	return started, nil
}

func New(
	operations Source,
) port.Operations {
	return starter{
		Operations: operations,
	}
}
