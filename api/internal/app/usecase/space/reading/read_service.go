package reading

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type readService struct {
	reader    repospace.Reader
	deletions Deletions
}

func (s *readService) Get(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	found, err := s.reader.Get(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: get %s: %w", id, err)
	}
	return found, nil
}

func (s *readService) List(
	ctx context.Context,
) (
	[]space.Space,
	error,
) {
	all, err := s.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase/space: list: %w", err)
	}
	operations, err := s.deletions.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase/space: list: deletions: %w", err)
	}
	vanishing := unfinishedDeletes(operations)
	return slices.DeleteFunc(all, func(held space.Space) bool {
		return vanishing[held.ID]
	}), nil
}

func unfinishedDeletes(
	operations []domainoperation.Operation,
) (
	spaces map[string]bool,
) {
	spaces = make(map[string]bool, len(operations))
	for _, op := range operations {
		spaces[op.Space] = spaces[op.Space] || isUnfinishedDelete(op)
	}
	return spaces
}

func isUnfinishedDelete(
	op domainoperation.Operation,
) bool {
	isDelete := op.Kind == structure.SpaceDeleteKind
	unfinished := op.State.Open() || op.State.Retryable()
	return isDelete && unfinished
}

func New(
	reader repospace.Reader,
	deletions Deletions,
) Reader {
	return &readService{reader: reader, deletions: deletions}
}
