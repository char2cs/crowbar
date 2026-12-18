package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
)

type starter struct {
	operations Operations
}

func (s starter) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation work.Operation,
	err error,
) {
	host, err := s.operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return finisher{host: host}, nil
}
