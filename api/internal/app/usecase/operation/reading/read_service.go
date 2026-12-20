package reading

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type readService struct {
	reader repooperation.Reader
}

func (s *readService) List(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	ops, err := s.reader.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase/operation: list: %w", err)
	}
	slices.SortStableFunc(ops, byUpdate)
	return ops, nil
}

func byUpdate(
	a domainoperation.Operation,
	b domainoperation.Operation,
) int {
	return a.UpdatedAt.Compare(b.UpdatedAt)
}

func (s *readService) Replay(
	ctx context.Context,
	key string,
	kind domainoperation.Kind,
	subject fact.Subject,
) (
	op domainoperation.Operation,
	found bool,
	err error,
) {
	if key == "" {
		return domainoperation.Operation{}, false, nil
	}
	if _, err := uuid.Parse(key); err != nil {
		return domainoperation.Operation{}, false, &problem.Error{
			Code:    problem.InvalidArgument,
			Message: "operation id " + key + " is not a UUID",
			Err:     err,
		}
	}
	known, err := s.reader.Get(ctx, key)
	if err != nil {
		return domainoperation.Operation{}, false, fmt.Errorf("usecase/operation: replay %s: %w", key, err)
	}
	if known == nil {
		return domainoperation.Operation{}, false, nil
	}
	if known.Kind != kind || subjectOf(*known) != subject {
		return domainoperation.Operation{}, false, &problem.Error{
			Code:    problem.OperationIDConflict,
			Message: fmt.Sprintf("operation %s is a %s of space %s", key, known.Kind, known.Space),
		}
	}
	return *known, true, nil
}

func subjectOf(
	op domainoperation.Operation,
) fact.Subject {
	return fact.Subject{Space: op.Space, Folder: op.Folder, Thread: op.Thread}
}

func New(
	reader repooperation.Reader,
) Reader {
	return &readService{reader: reader}
}
