package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/operation"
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
	operation operation.Operation,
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
) operation.Operations {
	return starter{
		Operations: operations,
	}
}
