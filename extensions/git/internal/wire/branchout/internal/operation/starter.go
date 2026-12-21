package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
)

type starter struct {
	Operations Source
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
	host, err := s.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return finisher{host: host}, nil
}

func New(
	operations Source,
) work.Operations {
	return starter{
		Operations: operations,
	}
}
