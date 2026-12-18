package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

type starter struct {
	operations Operations
}

func (s starter) Start(
	kind string,
	label string,
	folder string,
) (
	operation port.Operation,
	err error,
) {
	started, err := s.operations.Start(kind, label, &folder, nil)
	if err != nil {
		return nil, err
	}
	return started, nil
}
