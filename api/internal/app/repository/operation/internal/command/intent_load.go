package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func LoadIntent(
	ctx context.Context,
	ops store.Operations,
	id string,
) (
	intent Intent,
	err error,
) {
	found, err := ops.ByID(ctx, id)
	if err != nil {
		return Intent{}, err
	}
	if found == nil {
		return Intent{}, problem.New(problem.NotFound, "no operation "+id)
	}
	return Intent{
		Origin:        found.Origin,
		Action:        cloneAction(found.Action),
		Consent:       found.Consent,
		ResumeConsent: found.ResumeConsent,
	}, nil
}
