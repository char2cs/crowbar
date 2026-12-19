package intent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func LoadIntent(
	ctx context.Context,
	ops store.Operations,
	id string,
) (
	intent fact.Intent,
	err error,
) {
	found, err := ops.ByID(ctx, id)
	if err != nil {
		return fact.Intent{}, err
	}
	if found == nil {
		return fact.Intent{}, problem.New(problem.NotFound, "no operation "+id)
	}
	return fact.Intent{
		Origin:        found.Origin,
		Action:        CloneAction(found.Action),
		Consent:       found.Consent,
		ResumeConsent: found.ResumeConsent,
	}, nil
}
