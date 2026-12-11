package operation

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (u *usecase) Replay(
	ctx context.Context,
	key string,
	kind domainoperation.Kind,
	subject repooperation.Subject,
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
	known, err := u.reader.Get(ctx, key)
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
) repooperation.Subject {
	return repooperation.Subject{Space: op.Space, Folder: op.Folder, Thread: op.Thread}
}
