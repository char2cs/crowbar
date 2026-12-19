package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
)

type Starter struct {
	Operations Operations
}

func (s Starter) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation work.Operation,
	err error,
) {
	host, err := s.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return finisher{host: host}, nil
}
