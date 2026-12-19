package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

type Starter struct {
	Operations Operations
}

func (s Starter) Start(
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
