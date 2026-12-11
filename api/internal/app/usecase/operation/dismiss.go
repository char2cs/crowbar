package operation

import (
	"context"
	"fmt"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (u *usecase) Dismiss(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	if err := requireID(id); err != nil {
		return domainoperation.Operation{}, err
	}
	op, err := u.dismisser.Dismiss(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("usecase/operation: dismiss %s: %w", id, err)
	}
	return op, nil
}

func (u *usecase) DismissFailed(
	ctx context.Context,
	kind domainoperation.Kind,
	subject repooperation.Subject,
) error {
	if kind == "" {
		return problem.New(problem.InvalidArgument, "operation kind is required")
	}
	if err := u.dismisser.DismissFailed(ctx, kind, subject); err != nil {
		return fmt.Errorf("usecase/operation: dismiss failed %s: %w", kind, err)
	}
	return nil
}

func requireID(
	id string,
) error {
	if id == "" {
		return problem.New(problem.InvalidArgument, "operation id is required")
	}
	return nil
}
